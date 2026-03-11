package common

// Pagination represents the pagination information in responses
type Pagination struct {
	Total     uint64 `json:"total"`
	PageLimit uint   `json:"page_limit"`
	Page      uint   `json:"page"`
	HasMore   bool   `json:"has_more"`
}

// BaseResponse represents the common response structure
type BaseResponse struct {
	ResponseCode    int32  `json:"response_code"`
	ResponseMessage string `json:"response_message"`
}

type RespnseWithPagination[T any] struct {
	BaseResponse
	Pagination Pagination `json:"pagination"`
	Data       T          `json:"data"`
}

// Response represents a generic response with data
type ResponseWithData[T any] struct {
	BaseResponse
	Data T `json:"data"`
}

type Response struct {
	BaseResponse
}

// NewResponse creates a new response with the given data
func NewResponse[T any](responseCode int32, responseMessage string, data T) ResponseWithData[T] {
	return ResponseWithData[T]{
		BaseResponse: BaseResponse{
			ResponseCode:    responseCode,
			ResponseMessage: responseMessage,
		},
		Data: data,
	}
}

// NewResponseWithPagination creates a new response with pagination
func NewResponseWithPagination[T any](responseCode int32, responseMessage string, data T, pagination Pagination) RespnseWithPagination[T] {
	return RespnseWithPagination[T]{
		BaseResponse: BaseResponse{
			ResponseCode:    responseCode,
			ResponseMessage: responseMessage,
		},
		Pagination: pagination,
		Data:       data,
	}
}
