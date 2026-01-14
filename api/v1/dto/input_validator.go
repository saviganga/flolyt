package dto

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

var validate *validator.Validate

func InitValidator() {
	validate = validator.New(validator.WithRequiredStructEnabled())

	// register function to get tag name from json tags.
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
}

func Validate(i interface{}) error {
	err := validate.Struct(i)
	if err == nil {
		return nil
	}

	var invalidValidationError *validator.InvalidValidationError
	if errors.As(err, &invalidValidationError) {
		return invalidValidationError
	}

	var validationErrors []string
	for _, fe := range err.(validator.ValidationErrors) {
		if fe.Field() == "dateOfBirth" {
			validationErrors = append(validationErrors, "Date of birth must be in YYYY-MM-DD format")
			continue
		}

		field := friendlyFieldName(fe.StructNamespace()) // convert to user friendly name
		message := generateFriendlyMessage(fe)
		validationErrors = append(validationErrors, fmt.Sprintf("%s %s", field, message))
	}

	return fmt.Errorf("validation failed: %s", strings.Join(validationErrors, ", "))
}

func friendlyFieldName(namespace string) string {
	parts := strings.Split(namespace, ".")

	// Skip the root struct name (first part)
	if len(parts) <= 1 {
		return camelToWords(namespace)
	}
	parts = parts[1:]

	var resultParts []string
	for _, part := range parts {
		if strings.Contains(part, "[") {
			// e.g., Directors[0]
			field := part[:strings.Index(part, "[")]
			indexStr := part[strings.Index(part, "[")+1 : strings.Index(part, "]")]
			index, _ := strconv.Atoi(indexStr)
			resultParts = append(resultParts, fmt.Sprintf("%s %d", camelToWords(field), index+1))
		} else {
			resultParts = append(resultParts, camelToWords(part))
		}
	}

	return strings.Join(resultParts, " ")
}

func camelToWords(s string) string {
	var result []rune
	for i, r := range s {
		if i > 0 && unicode.IsUpper(r) && (i+1 < len(s) && unicode.IsLower(rune(s[i+1]))) {
			result = append(result, ' ')
		}
		result = append(result, r)
	}

	// Apply proper Unicode title casing
	caser := cases.Title(language.English)
	return caser.String(string(result))
}

func generateFriendlyMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "eq":
		return fmt.Sprintf("must be '%s'", fe.Param())
	case "min":
		return fmt.Sprintf("must be at least %s characters", fe.Param())
	case "max":
		return fmt.Sprintf("must be at most %s characters", fe.Param())
	case "email":
		return "must be a valid email address"
	case "uuid":
		return "must be a valid uuid"
	default:
		return fmt.Sprintf("failed validation (%s)", fe.Tag())
	}
}
