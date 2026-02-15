package internal

import "errors"

var (
	ErrDefault                   = errors.New("something went wrong")
	ErrCouldNotCreateHTTPRequest = errors.New("error could not create HTTP request")
	ErrExecuteMethodNotFound     = errors.New("execute method not found")
)

const (
	CodeDefault                   = "E999"
	CodeCouldNotCreateHTTPRequest = "E001"
	CodeExecuteMethodNotFound     = "E002"
)
