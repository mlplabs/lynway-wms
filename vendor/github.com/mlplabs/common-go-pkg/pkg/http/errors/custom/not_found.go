package custom

import "net/http"

type NotFoundError struct {
	code string
	err  error
}

func (e *NotFoundError) StatusCode() int { return http.StatusNotFound }
func (e *NotFoundError) ErrorCode() string {
	if e.code == "" {
		return "NOT FOUND"
	}
	return e.code
}
func (e *NotFoundError) Error() string { return e.err.Error() }

func NewNotFound(code string, err error) error {
	return &NotFoundError{code: code, err: err}
}
