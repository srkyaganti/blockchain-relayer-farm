package errors

import "fmt"

type AppError struct {
	Code    AppErrorCode
	Message string
}

func (e *AppError) Error() string {
	return fmt.Sprintf("code: %s, message: %s", e.Code, e.Message)
}
