package custom_error

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	commonDto "repo.blockfint.com/kbao/kbao-membership-service/dto/common"
)

const errorCodeBase = 0

const (
	// original codes
	UnknownError         int32 = errorCodeBase + 1
	InvalidJSONString    int32 = errorCodeBase + 2
	InputValidationError int32 = errorCodeBase + 3
	BadRequestError      int32 = errorCodeBase + 4

	// proprietary codes
	DatabaseError       int32 = errorCodeBase + 8
	ThinkerServiceError int32 = errorCodeBase + 9

	BadRequest       int32  = 400
	BadRequestString string = "bad request"
	NoRequestString  string = "no request in body"

	DataNotFound       int32  = 404
	DataNotFoundString string = "data not found"

	Unauthorize       int32  = 401
	UnauthorizeString string = "unauthorize"

	InternalServerError       int32  = 500
	InternalServerErrorString string = "internal server error"
)

// FieldError represents a validation error for a specific field
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationError represents a collection of field validation errors
type ValidationError struct {
	FieldErrors []FieldError
}

func (v ValidationError) Error() string {
	errors, _ := json.Marshal(v.FieldErrors)
	return fmt.Sprintf("validation failed: %s", string(errors))
}

// NewValidationError creates a new validation error with field errors
func NewValidationError(fieldErrors []FieldError) error {
	return ValidationError{
		FieldErrors: fieldErrors,
	}
}

// ErrorCode represents the application error codes
type ErrorCode struct {
	HTTPCode        int
	ResponseCode    int32
	ResponseMessage string
}

func (errCode ErrorCode) Error() string {
	return errCode.ResponseMessage
}

var (
	// ErrValidation represents validation error
	Success = ErrorCode{
		HTTPCode:        http.StatusOK,
		ResponseCode:    0,
		ResponseMessage: "Success",
	}

	// ErrValidation represents validation error
	ErrValidation = ErrorCode{
		HTTPCode:        http.StatusBadRequest,
		ResponseCode:    900001,
		ResponseMessage: "Request payload validation failed",
	}

	// ErrDatabaseConnection represents database connection error
	ErrDatabaseConnection = ErrorCode{
		HTTPCode:        http.StatusInternalServerError,
		ResponseCode:    900003,
		ResponseMessage: "Database connection has problem",
	}

	// ErrInsufficientBalance represents insufficient balance error
	ErrInsufficientBalance = ErrorCode{
		HTTPCode:        http.StatusBadRequest,
		ResponseCode:    900010,
		ResponseMessage: "Insufficient balance",
	}

	// ErrExchangeRateNotFound represents exchange rate not found error
	ErrExchangeRateNotFound = ErrorCode{
		HTTPCode:        http.StatusBadRequest,
		ResponseCode:    900011,
		ResponseMessage: "Exchange rate not found",
	}

	// ErrCustomerNotFound represents customer not found error
	ErrCustomerNotFound = ErrorCode{
		HTTPCode:        http.StatusNotFound,
		ResponseCode:    900012,
		ResponseMessage: "Customer not found",
	}

	// ErrPointNotFound represents point type not found error
	ErrPointNotFound = ErrorCode{
		HTTPCode:        http.StatusNotFound,
		ResponseCode:    900013,
		ResponseMessage: "Point type not found",
	}
)

// ErrorResponse creates a new error response
func ErrorResponse(err error, message ...string) commonDto.Response {
	var errCode ErrorCode
	var fieldErrors []FieldError

	// Check if the error is a ValidationError
	if validationErr, ok := err.(ValidationError); ok {
		errCode = ErrValidation
		fieldErrors = validationErr.FieldErrors
	} else if errorCode, ok := err.(ErrorCode); ok {
		errCode = errorCode
	} else {
		// Default to ErrValidation if error type is unknown
		errCode = ErrValidation
	}
	responseMessage := errCode.ResponseMessage
	if len(fieldErrors) > 0 {
		// Format field errors in a readable way
		var errorMessages []string
		for _, fe := range fieldErrors {
			errorMessages = append(errorMessages, fmt.Sprintf("%s: %s", fe.Field, fe.Message))
		}

		responseMessage = fmt.Sprintf("%s: [%s]", errCode.ResponseMessage, strings.Join(errorMessages, ", "))
	} else if len(message) > 0 && message[0] != "" {
		errCode.ResponseMessage = fmt.Sprintf("%s: [%s]", errCode.ResponseMessage, message[0])
	}
	return commonDto.Response{
		BaseResponse: commonDto.BaseResponse{
			ResponseCode:    errCode.ResponseCode,
			ResponseMessage: responseMessage,
		},
	}
}
