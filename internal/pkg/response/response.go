package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	SuccessCode int = iota
	FailCode
)

var errorMessages = map[int]string{
	SuccessCode: "success",
	FailCode:    "operation failed",
}

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func Success(ctx *gin.Context, message string, data interface{}) {
	if message == "" {
		message = GetMessage(SuccessCode)
	}
	resp := &Response{
		Code:    SuccessCode,
		Message: message,
		Data:    data,
	}
	ctx.JSON(http.StatusOK, resp)
}

func Error(ctx *gin.Context, message string, data interface{}) {
	if message == "" {
		message = GetMessage(FailCode)
	}
	resp := &Response{
		Code:    FailCode,
		Message: message,
		Data:    data,
	}
	ctx.JSON(http.StatusOK, resp)
}

func CustomError(ctx *gin.Context, code int, message string, data interface{}) {
	if message == "" {
		message = GetMessage(code)
	}

	resp := &Response{
		Code:    code,
		Message: message,
		Data:    data,
	}

	statusCode := getHTTPStatusCode(code)
	ctx.JSON(statusCode, resp)
}

func AbortWithErrorResponse(ctx *gin.Context, code int, message string, data interface{}) {
	if message == "" {
		message = GetMessage(code)
	}

	resp := &Response{
		Code:    code,
		Message: message,
		Data:    data,
	}

	statusCode := getHTTPStatusCode(code)
	ctx.AbortWithStatusJSON(statusCode, resp)
}

func GetMessage(code int) string {
	if msg, exists := errorMessages[code]; exists {
		return msg
	}
	return "unknown error"
}

func getHTTPStatusCode(code int) int {
	switch {
	case code == SuccessCode:
		return http.StatusOK
	case code >= 400 && code < 500:
		return http.StatusBadRequest
	case code >= 10000:
		return http.StatusBadRequest
	case code >= 500:
		return http.StatusInternalServerError
	default:
		return http.StatusOK
	}
}

func (r *Response) IsSuccess() bool {
	return r.Code == SuccessCode
}

func (r *Response) IsError() bool {
	return r.Code != SuccessCode
}
