package apperror

import "fmt"

type AppError struct {
	HTTPStatus int
	Title      string
	Detail     string
}

func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Title, e.Detail)
}

// WithDetail 回傳帶有具體 detail 的新 AppError
func (e *AppError) WithDetail(detail string) *AppError {
	return &AppError{
		HTTPStatus: e.HTTPStatus,
		Title:      e.Title,
		Detail:     detail,
	}
}

var (
	ErrNotFound   = &AppError{HTTPStatus: 404, Title: "Not Found"}
	ErrBadRequest = &AppError{HTTPStatus: 400, Title: "Bad Request"}
	ErrInternal   = &AppError{HTTPStatus: 500, Title: "Internal Server Error"}
)

// ProblemDetail 是 RFC 9457 錯誤回應格式，供 Swagger 文件使用
type ProblemDetail struct {
	Type     string `json:"type"     example:"about:blank"`
	Title    string `json:"title"    example:"Not Found"`
	Status   int    `json:"status"   example:"404"`
	Detail   string `json:"detail"   example:"task with id 42 does not exist"`
	Instance string `json:"instance" example:"/api/v1/tasks/42"`
}
