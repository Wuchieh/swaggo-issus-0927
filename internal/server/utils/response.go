package utils

import (
	"net/http"
)

type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func ResponseSuccess(data ...any) *Response {
	return CreateResponse(http.StatusOK, "success", data...)
}

func SuccessResponse(data ...any) *Response {
	return ResponseSuccess(data...)
}

func CreateResponse(code int, message string, data ...any) *Response {
	return &Response{
		Code:    code,
		Message: message,
		Data: (func() any {
			switch len(data) {
			case 0:
				return nil
			case 1:
				return data[0]
			default:
				return data
			}
		})(),
	}
}

type ErrorHandler struct {
	Code    int
	Message string
	Data    any
}

func (h *ErrorHandler) Response() *Response {
	return &Response{
		Code:    h.Code,
		Message: h.Message,
		Data:    h.Data,
	}
}
