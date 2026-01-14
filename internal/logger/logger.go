package logger

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/saviganga/flolyt/config"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/saviganga/flolyt/internal/utils/httputil"

	appErrors "github.com/saviganga/flolyt/common/errors"
)

const (
	// LogStrRequestIDLevel log request id value
	LogStrRequestIDLevel = "request-id"
	// LogStrPayloadLevel log payload value
	LogStrPayloadLevel = "payload"
	// LogStrResponseLevel log response value
	LogStrResponseLevel = "response"
	// LogStrPackageLevel log package name value
	LogStrPackageLevel = "package_name"
	// LogStrKeyMethod log method name value
	LogStrKeyMethod = "method_name"
)

type Component Field

var (
	componentLogger = Component{
		Key:   "Component",
		Value: "Logger",
	}

	ComponentDatabase = Component{
		Key:   "Component",
		Value: "Database",
	}

	ComponentAirByteService = Component{
		Key:   "Component",
		Value: "AirByte",
	}

	ComponentOauthService = Component{
		Key:   "Component",
		Value: "Oauth",
	}
)

// Level represents the severity of the log message.
type Level int8

const (
	DEBUG Level = iota - 1
	INFO
	WARN
	ERROR
	FATAL
)

type Logger struct {
	zap                       *zap.Logger
	errorReportChannelWebhook string
	environment               string
	newFields                 []Field
}

type ErrorLogger interface {
	Warn(err error, component Component, requestID string, fields ...Field)
	Error(err error, component Component, requestID string, fields ...Field)
	Info(msg string, component Component, requestID string, fields ...Field)
	Fatal(err error, component Component, requestID string, fields ...Field)
	Debug(msg string, fields ...Field)
	InfoWithoutRequestID(msg string, fields ...Field)
}

// Field represents a key-value pair for structured logging
type Field struct {
	Key   string
	Value interface{}
}

func NewField(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}

func NewLogger(env *config.Config, level Level, errorReportChannelWebhook string, logDestination io.WriteCloser) (*Logger, error) {
	w := zapcore.AddSync(logDestination)
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "timestamp"
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		w,
		zapcore.Level(level),
	)

	zapLogger := zap.New(core)

	return &Logger{
		zap:                       zapLogger,
		environment:               env.Environment,
		errorReportChannelWebhook: errorReportChannelWebhook,
	}, nil
}

// NewSilentLogger creates a logger that silences all log output
func NewSilentLogger(env config.Config) (*Logger, error) {
	zapConfig := zap.NewDevelopmentConfig()
	zapConfig.Level = zap.NewAtomicLevelAt(zap.FatalLevel + 1)
	zapLogger, err := zapConfig.Build()
	if err != nil {
		return nil, err
	}
	return &Logger{
		zap:         zapLogger,
		environment: env.Environment,
	}, nil
}

func (l *Logger) InfoWithoutRequestID(msg string, fields ...Field) {
	l.zap.Info(msg, toZapFields(fields)...)
}

func (l *Logger) Debug(msg string, fields ...Field) {
	l.zap.Debug(msg, toZapFields(fields)...)
}

func (l *Logger) Warn(err error, component Component, requestID string, fields ...Field) {
	fields = append(fields, NewField("request_id", requestID))
	l.zap.Warn(err.Error(), toZapFieldsWithComponent(component, fields)...)
	l.sendErrorToErrorLogServer(requestID, err, "WARN", component, fields...)
}

func (l *Logger) Error(err error, component Component, requestID string, fields ...Field) {
	fields = append(fields, NewField("request_id", requestID))
	l.zap.Error(err.Error(), toZapFieldsWithComponent(component, fields)...)
	l.sendErrorToErrorLogServer(requestID, err, "ERROR", component, fields...)
}

func (l *Logger) Err(err error, requestID string, fields ...Field) {
	if len(l.newFields) > 0 {
		fields = append(fields, l.newFields...)
	}
	fields = append(fields, NewField("request_id", requestID))
	l.zap.Error(err.Error(), toZapFields(fields)...)
	l.sendErrorToErrorLogServer(requestID, err, "ERROR", Component{}, fields...)
}

func (l *Logger) Info(message string, component Component, requestID string, fields ...Field) {
	fields = append(fields, NewField("request_id", requestID))
	l.zap.Info(message, toZapFieldsWithComponent(component, fields)...)
}

// Fatal logs error and panics
func (l *Logger) Fatal(err error, component Component, requestID string, fields ...Field) {
	fields = append(fields, NewField("request_id", requestID))
	l.zap.Fatal(err.Error(), toZapFieldsWithComponent(component, fields)...)
	l.sendErrorToErrorLogServer(requestID, err, "FATAL", component, fields...)
}

func (l *Logger) Flush() error {
	return l.zap.Sync()
}

// With to chain logs
func (l *Logger) With(fields ...Field) *Logger {
	newFields := slices.Clone(l.newFields)
	newFields = append(newFields, fields...)

	return &Logger{
		zap:                       l.zap,
		errorReportChannelWebhook: l.errorReportChannelWebhook,
		environment:               l.environment,
		newFields:                 newFields,
	}
}

// RequestLogger is a middleware that logs HTTP requests using the configured log
//
// RequestLogger also sends error to an error log server
func RequestLogger(log *Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			wrappedWriter := &responseWriter{ResponseWriter: w}
			next.ServeHTTP(wrappedWriter, r)

			log.InfoWithoutRequestID(fmt.Sprintf("REQUEST-%s", middleware.GetReqID(r.Context())),
				NewField("method", r.Method),
				NewField("url", r.URL.String()),
				NewField("status", wrappedWriter.statusCode),
				NewField("client_ip", getIPAddressFromRequest(r)),
				NewField("response_time", fmt.Sprintf("%v milliseconds", time.Since(start).Milliseconds())),
			)
		})
	}
}

func getIPAddressFromRequest(r *http.Request) string {
	ipAddress := r.Header.Get("X-Real-IP")

	if ipAddress == "" {
		ipAddresses := r.Header.Get("X-Forwarded-For")
		ips := strings.Split(ipAddresses, ",")
		ipAddress = strings.TrimSpace(ips[0])
	}

	if ipAddress == "" {
		ipAddress, _, _ = net.SplitHostPort(r.RemoteAddr)
	}

	return ipAddress
}

// toZapFields converts our custom Field type to zap.Field, keeping zap.Field encapsulated.
func toZapFields(fields []Field) []zap.Field {
	zapFields := make([]zap.Field, len(fields))
	for i, field := range fields {
		zapFields[i] = zap.Any(field.Key, field.Value)
	}
	return zapFields
}

func toZapFieldsWithComponent(component Component, fields []Field) []zap.Field {
	zapFields := make([]zap.Field, len(fields)+1)
	zapFields[0] = zap.Any(component.Key, component.Value)
	for i, field := range fields {
		zapFields[i+1] = zap.Any(field.Key, field.Value)
	}
	return zapFields
}

// responseWriter is a custom http.ResponseWriter to capture the status code.
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader overrides http.ResponseWriter.WriteHeader to capture status code
func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

func (l *Logger) sendErrorToErrorLogServer(requestID string, err error, severity string, component Component, fields ...Field) {
	if strings.ToLower(l.environment) == "local" {
		return
	}

	raw, err := json.Marshal(newErrorLog(err, severity, component, fields...))
	if err != nil {
		l.Error(err, componentLogger, requestID, NewField("method", "send error to error log server"), NewField("message", "failed to marshal error"))
		return
	}

	var respBodyAsText string
	resp := &httputil.RestAPIResponse{
		DecodeErrorResponseBodyInto: &errorLogServerResponse{},
		NonJSONResponseBodyInto:     respBodyAsText,
	}
	err = httputil.SendPostRequest(l.errorReportChannelWebhook, raw, nil, resp)
	if err != nil {
		if resp.StatusCode == http.StatusOK {
			return
		}
		if errors.Is(err, appErrors.ErrUnexpectedResponseContentType) {
			l.zap.Error(fmt.Sprintf("non JSON response: status-code: %d__Response-body: %s__error: %s",
				resp.StatusCode, resp.NonJSONResponseBodyInto, err.Error()), zap.Any(componentLogger.Key, componentLogger.Value))
			return
		}
		l.zap.Error(fmt.Sprintf("failed to send error to error log server: %s", err.Error()), zap.Any(componentLogger.Key, componentLogger.Value))
		return
	}

	errMsg := resp.DecodeErrorResponseBodyInto.(*errorLogServerResponse)
	if errMsg != nil {
		l.zap.Error(fmt.Sprintf("failed to send error to error log server: %s", errMsg.Message), zap.Any(componentLogger.Key, componentLogger.Value))
		return
	}
}

type errorLogServerResponse struct {
	Message string `json:"message"`
}

type slackBlock struct {
	Type   string      `json:"type"`
	Text   *slackText  `json:"text,omitempty"`
	Fields []slackText `json:"fields,omitempty"`
}

type slackText struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func newErrorLog(err error, severity string, component Component, fields ...Field) map[string]interface{} {
	slackFields := make([]slackText, len(fields))
	for i, field := range fields {
		slackFields[i] = slackText{
			Type: "mrkdwn",
			Text: fmt.Sprintf("%s: %s", field.Key, field.Value),
		}
	}
	var lagosTime string
	location, _ := time.LoadLocation("Africa/Lagos")
	lagosTime = time.Now().In(location).Format("Monday, 02 January 2006 03:04 pm")

	return map[string]interface{}{
		"blocks": []slackBlock{
			{
				Type: "header",
				Text: &slackText{
					Type: "plain_text",
					Text: "🚨*Error Alert*",
				},
			},
			{
				Type: "section",
				Text: &slackText{
					Type: "mrkdwn",
					Text: fmt.Sprintf("**Timestamp**: `%s`", lagosTime),
				},
			},
			{
				Type: "header",
				Text: &slackText{
					Type: "plain_text",
					Text: err.Error(),
				},
			},
			{
				Type:   "section",
				Fields: slackFields,
			},
			{
				Type: "section",
				Text: &slackText{
					Type: "mrkdwn",
					Text: fmt.Sprintf("*Component: %s*", component.Value),
				},
			},
			{
				Type: "section",
				Text: &slackText{
					Type: "mrkdwn",
					Text: fmt.Sprintf("Stack: ```%s```", getStackTrace()),
				},
			},
			{
				Type: "section",
				Text: &slackText{
					Type: "mrkdwn",
					Text: fmt.Sprintf("SEVERITY: %s", severity),
				},
			},
			{
				Type: "divider",
			},
		},
	}
}

func getStackTrace() string {
	buf := make([]uintptr, 3) // Capture up to 2 frames
	n := runtime.Callers(5, buf)
	frames := runtime.CallersFrames(buf[:n])

	stackTrace := ""
	for frame, more := frames.Next(); more; frame, more = frames.Next() {
		stackTrace += fmt.Sprintf("%s\n\t%s:%d\n", frame.Function, frame.File, frame.Line)
	}

	return stackTrace
}
