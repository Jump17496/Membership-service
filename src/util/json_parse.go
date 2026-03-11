package util

import (
	"encoding/json"
	"fmt"
	"reflect"

	"repo.blockfint.com/kbao/kbao-membership-service/custom_error"
)

func JsonUnmarshal(body []byte, dst any) ([]custom_error.FieldError, error) {
	var fieldErrors []custom_error.FieldError
	err := json.Unmarshal(body, dst)
	switch e := err.(type) {
	case *json.UnmarshalTypeError:
		targetType := normalizeTypeName(e.Type)
		fieldErrors = append(fieldErrors, custom_error.FieldError{
			Field:   e.Field,
			Message: fmt.Sprintf("%s must be a %s", e.Field, targetType),
		})
		return fieldErrors, nil
	}

	return fieldErrors, err
}

func normalizeTypeName(t reflect.Type) string {
	if t == nil {
		return "unknown"
	}
	switch t.Kind() {
	case reflect.String:
		return "string"
	case reflect.Bool:
		return "boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "number"
	case reflect.Float32, reflect.Float64:
		return "float"
	case reflect.Slice, reflect.Array:
		return "array"
	default:
		return "object"
	}
}
