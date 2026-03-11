package util

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-playground/validator"
)

func ParseValidationErrorToString(err error) (bool, string) {
	isValidationError := false
	message := ""

	if err == nil {
		return isValidationError, message
	}

	switch castType := err.(type) {
	case validator.ValidationErrors:
		isValidationError = true
		for _, validateError := range castType {
			message += fmt.Sprintf("field: %s validate error on tag: %s\n", validateError.Field(), validateError.Tag())
		}
	}

	return isValidationError, strings.TrimSpace(message)
}

func GetFloat64Ptr(value *float64) float64 {
	if value == nil {
		return 0
	}
	return *value
}

func GetTimePtr(value *time.Time) time.Time {
	if value == nil {
		return time.Time{}
	}
	return *value
}
