package internal

import "errors"

var (
	ErrDefault                   = errors.New("something went wrong")
	ErrCouldNotCreateHTTPRequest = errors.New("error could not create HTTP request")
)

const (
	CodeDefault                   = "E999"
	CodeCouldNotCreateHTTPRequest = "E001"
)
