package internal

import "errors"

var (
	ErrDefault                   = errors.New("something went wrong")
	ErrCouldNotCreateHTTPRequest = errors.New("error could not create HTTP request")
	ErrExecuteMethodNotFound     = errors.New("execute method not found")
	ErrMethodNotAllowed          = errors.New("method not allowed")
)

const (
	CodeDefault                   = "E999"
	CodeCouldNotCreateHTTPRequest = "E001"
	CodeExecuteMethodNotFound     = "E002"
	CodeMethodNotAllowed          = "E003"
)
