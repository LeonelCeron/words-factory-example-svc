package client

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"time"
	"words-factory-example-svc/internal"
)

type HTTPRequest struct {
	logger  *slog.Logger
	client  *http.Client
	request *http.Request
}

func NewHTTPRequest(
	ctx context.Context,
	logger *slog.Logger,
	method, url string,
	body []byte,
	client *http.Client,
) (HTTPRequest, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		logger.ErrorContext(ctx, "could not create HTTP request", "error", err)
		return HTTPRequest{}, internal.ErrCouldNotCreateHTTPRequest
	}
	return HTTPRequest{
		client:  client,
		request: req,
	}, nil
}

func (r *HTTPRequest) AddHeader(key, value string) *HTTPRequest {
	r.request.Header.Add(key, value)
	return r
}

func (r *HTTPRequest) SetHeader(key, value string) *HTTPRequest {
	r.request.Header.Set(key, value)
	return r
}

func (r *HTTPRequest) AddQueryParam(key, value string) *HTTPRequest {
	r.request.URL.Query().Add(key, value)
	return r
}

func (r *HTTPRequest) SetQueryParam(key, value string) *HTTPRequest {
	r.request.URL.Query().Set(key, value)
	return r
}

func (r *HTTPRequest) Do() (*http.Response, error) {
	return r.client.Do(r.request)
}

// NewHTTPClient HTTP client with advanced configuration
func NewHTTPClient() *http.Client {
	transport := &http.Transport{
		MaxIdleConns:        100,              // Maximum idle connections
		MaxIdleConnsPerHost: 10,               // Maximum idle connections per host
		IdleConnTimeout:     90 * time.Second, // Idle connection timeout
		DisableCompression:  false,            // Enable compression
		DisableKeepAlives:   false,            // Enable keep-alives
		ForceAttemptHTTP2:   true,             // Enable ForceAttemptHTTP2
	}

	return &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}
}
