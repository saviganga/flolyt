package httputil

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	appErrors "github.com/saviganga/flolyt/common/errors"
)

var httpClient *http.Client

func InitHTTPClient() {
	httpClient = &http.Client{
		Transport: &http.Transport{
			DialContext: (&net.Dialer{
				Timeout:   10 * time.Second,
				KeepAlive: 60 * time.Second,
			}).DialContext,
			MaxIdleConns:          1000,
			MaxIdleConnsPerHost:   1000,
			MaxConnsPerHost:       1000,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
		},
		Timeout: 15 * time.Second,
	}
}

type RestAPIResponse struct {
	StatusCode              int
	DecodeResponseBodyInto  interface{}
	NonJSONResponseBodyInto string
	// if status code is 4xx, decode response body into DecodeErrorResponseBodyInto
	DecodeErrorResponseBodyInto interface{}
}

// SendPostRequest to `url` and decode response into `decodeResponseInto` if response status code is 2xx or 4xx
//
// If status code is 5xx ErrDestinationServer5xx is returned.
//
// SendPostRequest expects an application/json response Content-Type, however if response is any other response type
// response body is parsed into RestAPIResponse.NonJSONResponseBodyInto and ErrUnexpectedResponseContentType is returned
func SendPostRequest(url string, body []byte, headers map[string]string, decodeResponseInto *RestAPIResponse) error {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	if headers == nil {
		req.Header.Set("Content-Type", "application/json")
	} else {
		// req.Header.Set("Content-Type", "application/json")
		for key, value := range headers {
			req.Header.Set(key, value)
		}
	}

	resp, err := doRequestWithRetry(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w: %w", err, appErrors.ErrConnectionFailed)
	}

	defer func(Body io.ReadCloser) {
		err = Body.Close()
	}(resp.Body)

	if is5xxStatusCode(resp.StatusCode) {
		return appErrors.ErrDestinationServer5xx
	}

	if resp.StatusCode == http.StatusUnprocessableEntity {
		return appErrors.ErrDestinationServer5xx
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w: %w", appErrors.ErrProcessingPayload, err)
	}

	decodeResponseInto.StatusCode = resp.StatusCode
	if !containsJSONContent(resp) {
		printNonJSONResponse(resp.StatusCode, respBody)
		decodeResponseInto.NonJSONResponseBodyInto = string(respBody)
		return fmt.Errorf("%s response: %w", resp.Header.Get("Content-Type"), appErrors.ErrUnexpectedResponseContentType)
	}

	if is4xxStatusCode(resp.StatusCode) {
		if err = json.Unmarshal(respBody, decodeResponseInto.DecodeErrorResponseBodyInto); err != nil {
			return fmt.Errorf("failed to decode JSON error response on %d status code and body %v: %w",
				resp.StatusCode, respBody, err)
		}
		return nil
	}

	if err = json.Unmarshal(respBody, decodeResponseInto.DecodeResponseBodyInto); err != nil {
		return fmt.Errorf("failed to decode JSON response: %w: %w", err, appErrors.ErrProcessingPayload)
	}

	return nil
}

func SendMultipartPostRequest(
	url string,
	body *bytes.Buffer,
	writer *multipart.Writer,
	headers map[string]string,
	decodeResponseInto *RestAPIResponse,
) error {
	// close the multipart writer
	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to close multipart writer: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, url, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// set multipart content type
	req.Header.Set("Content-Type", writer.FormDataContentType())
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := doRequestWithRetry(req)
	if err != nil {
		return fmt.Errorf("%w: %w", appErrors.ErrConnectionFailed, err)
	}
	defer resp.Body.Close()

	if is5xxStatusCode(resp.StatusCode) {
		return appErrors.ErrDestinationServer5xx
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w: %w", appErrors.ErrProcessingPayload, err)
	}

	decodeResponseInto.StatusCode = resp.StatusCode
	if !containsJSONContent(resp) {
		printNonJSONResponse(resp.StatusCode, respBody)
		decodeResponseInto.NonJSONResponseBodyInto = string(respBody)
		return fmt.Errorf("%s response: %w", resp.Header.Get("Content-Type"), appErrors.ErrUnexpectedResponseContentType)
	}

	if is4xxStatusCode(resp.StatusCode) {
		if err = json.Unmarshal(respBody, decodeResponseInto.DecodeErrorResponseBodyInto); err != nil {
			return fmt.Errorf("failed to decode JSON error response on %d status code and body %v: %w",
				resp.StatusCode, respBody, err)
		}
		return nil
	}

	if err = json.Unmarshal(respBody, decodeResponseInto.DecodeResponseBodyInto); err != nil {
		return fmt.Errorf("failed to decode JSON response: %w: %w", err, appErrors.ErrProcessingPayload)
	}

	return nil
}

func SendDigitalPulsePostRequest(url string, body []byte, headers map[string]string, decodeResponseInto *RestAPIResponse) error {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	if headers == nil {
		req.Header.Set("Content-Type", "application/json")
	} else {
		req.Header.Set("Content-Type", "application/json")
		for key, value := range headers {
			req.Header.Set(key, value)
		}
	}

	resp, err := doRequestWithRetry(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w: %w", err, appErrors.ErrConnectionFailed)
	}

	defer func(Body io.ReadCloser) {
		err = Body.Close()
	}(resp.Body)

	if is5xxStatusCode(resp.StatusCode) {
		return errors.New("service unavailable")
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	decodeResponseInto.StatusCode = resp.StatusCode
	if !containsJSONContent(resp) {
		printNonJSONResponse(resp.StatusCode, respBody)
		decodeResponseInto.NonJSONResponseBodyInto = string(respBody)
		return fmt.Errorf("expected response type: 'application/json' but got %s: %w", resp.Header.Get("Content-Type"), appErrors.ErrUnexpectedResponseContentType)
	}

	if is4xxStatusCode(resp.StatusCode) {
		if err = json.Unmarshal(respBody, decodeResponseInto.DecodeErrorResponseBodyInto); err != nil {
			return fmt.Errorf("failed to decode JSON error response on %d status code and body %v: %w",
				resp.StatusCode, respBody, err)
		}
		return nil
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(respBody, &raw); err != nil {
		return fmt.Errorf("failed to decode to raw map: %w", err)
	}

	if status, ok := raw["status"]; ok {
		switch v := status.(type) {
		case float64:
			raw["status"] = fmt.Sprintf("%.0f", v)
		}
	}

	updatedRespBody, err := json.Marshal(raw)
	if err != nil {
		return fmt.Errorf("failed to re-marshal adjusted response: %w", err)
	}

	if err = json.Unmarshal(updatedRespBody, decodeResponseInto.DecodeResponseBodyInto); err != nil {
		return fmt.Errorf("failed to decode JSON response: %w", err)
	}

	return nil
}

// SendGetRequest sends and handles only responses with Content-Type application/json
func SendGetRequest(url string, queryParams map[string]string, headers map[string]string, decodeResponseInto *RestAPIResponse) error {
	if queryParams != nil {
		var err error
		for key, value := range queryParams {
			url, err = AppendQueryParam(url, key, value)
			if err != nil {
				return fmt.Errorf("failed to append query parameter (%s - %s): %w", key, value, err)
			}
		}
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	// Send the request
	resp, err := doRequestWithRetry(req)
	if err != nil {
		return fmt.Errorf("%w: %w", appErrors.ErrConnectionFailed, err)
	}

	defer func(Body io.ReadCloser) {
		err = Body.Close()
	}(resp.Body)

	if is5xxStatusCode(resp.StatusCode) {
		return appErrors.ErrDestinationServer5xx
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	decodeResponseInto.StatusCode = resp.StatusCode
	if !containsJSONContent(resp) {
		printNonJSONResponse(resp.StatusCode, respBody)
		decodeResponseInto.NonJSONResponseBodyInto = string(respBody)
		return fmt.Errorf("%s response: %w", resp.Header.Get("Content-Type"), appErrors.ErrUnexpectedResponseContentType)
	}

	if is4xxStatusCode(resp.StatusCode) {
		if err = json.Unmarshal(respBody, decodeResponseInto.DecodeErrorResponseBodyInto); err != nil {
			return fmt.Errorf("failed to decode JSON error response: %w", err)
		}
		return nil
	}

	if err = json.Unmarshal(respBody, decodeResponseInto.DecodeResponseBodyInto); err != nil {
		return fmt.Errorf("failed to decode JSON response: %w", err)
	}

	return nil
}

func doRequestWithRetry(req *http.Request) (resp *http.Response, err error) {
	backoff := time.Millisecond * 300
	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		resp, err = httpClient.Do(req)
		if err == nil && resp.StatusCode < 500 {
			return resp, nil
		}

		// Close response body before retrying
		if resp != nil {
			_ = resp.Body.Close()
		}

		time.Sleep(backoff)
		backoff *= 2 // Exponential backoff
	}

	if err != nil {
		fmt.Printf(
			"+++++++++++++++++++++++++\n"+
				"doRequestWithRetry: %+v\n"+
				"+++++++++++++++++++++++++\n",
			err,
		)
	}

	return nil, fmt.Errorf("request failed after %d retries", maxRetries)
}

func is5xxStatusCode(statusCode int) bool {
	return statusCode >= 500 && statusCode < 600
}

func is4xxStatusCode(statusCode int) bool {
	return statusCode >= 400 && statusCode < 500
}

func containsJSONContent(resp *http.Response) bool {
	contentType := resp.Header.Get("Content-Type")
	return strings.HasPrefix(contentType, "application/json")
}

// AppendQueryParam appends a key-value pair as a query parameter to the given URL.
func AppendQueryParam(baseURL, key, value string) (string, error) {
	// Parse the base URL
	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("failed to parse baseURL: %w", err)
	}

	// Get the query parameters and add the new key-value pair
	queryParams := parsedURL.Query()
	queryParams.Add(key, value)
	parsedURL.RawQuery = queryParams.Encode()

	// Return the updated URL as a string
	return parsedURL.String(), nil
}

// SendGetRequestNoResponse sends and handles only responses with Content-Type application/json
func SendGetRequestNoResponse(url string, queryParams map[string]string, _ map[string]string, decodeResponseInto *RestAPIResponse) error {
	if queryParams != nil {
		var err error
		for key, value := range queryParams {
			url, err = AppendQueryParam(url, key, value)
			if err != nil {
				return fmt.Errorf("failed to append query parameter (%s - %s): %w", key, value, err)
			}
		}
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers to the request
	//if headers != nil {
	//	req.Header.Set("Content-Type", "application/json")
	//	for key, value := range headers {
	//		req.Header.Set(key, value)
	//	}
	//} else {
	//	headers = map[string]string{
	//		"Content-Type": "application/json",
	//	}
	//}

	// Send the request
	resp, err := doRequestWithRetry(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}

	defer func(Body io.ReadCloser) {
		err = Body.Close()
	}(resp.Body)

	if is5xxStatusCode(resp.StatusCode) {
		return appErrors.ErrConnectionFailed
	}

	decodeResponseInto.StatusCode = resp.StatusCode

	if is4xxStatusCode(resp.StatusCode) {
		return nil
	}

	return nil
}

func printNonJSONResponse(statusCode int, respBody []byte) {
	bodyStr := string(respBody)
	maxLen := 500
	if len(bodyStr) > maxLen {
		bodyStr = bodyStr[:maxLen] + "... [truncated]"
	}

	fmt.Printf(
		"+++++++++++++++++++++++++\n"+
			"HTTP %d response body:\n"+
			"%s\n"+
			"+++++++++++++++++++++++++\n",
		statusCode, bodyStr,
	)
}
