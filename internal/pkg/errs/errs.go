package errs

import (
	"fmt"
	"net/http"
)

type Error struct {
	Code       int32
	Msg        string
	HTTPStatus int
}

func (e *Error) Error() string {
	return fmt.Sprintf("code: %d, msg: %s", e.Code, e.Msg)
}

func (e *Error) WithMsg(msg string) *Error {
	return &Error{Code: e.Code, Msg: msg, HTTPStatus: e.HTTPStatus}
}

func New(code int32, msg string, httpStatus int) *Error {
	return &Error{Code: code, Msg: msg, HTTPStatus: httpStatus}
}

var (
	ParamErr     = New(10001, "参数错误", http.StatusBadRequest)
	InternalErr  = New(10002, "系统内部错误", http.StatusInternalServerError)
	RateLimitErr = New(10003, "请求过于频繁", http.StatusTooManyRequests)
)
