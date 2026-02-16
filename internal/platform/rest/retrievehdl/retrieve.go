package retrievehdl

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"words-factory-example-svc/internal"
	"words-factory-example-svc/internal/operations/retrieve"
)

type handler struct {
	logger  *slog.Logger
	service retrieve.MessageRetriever
}

func NewHandler(logger *slog.Logger, service retrieve.MessageRetriever) *handler {
	return &handler{logger: logger, service: service}
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("content-type", "application/json")
	ctx := context.Background()

	if r.Method != http.MethodGet {
		h.encodeError(ctx, w, internal.ErrMethodNotAllowed)
		return
	}
	var req Request
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.logger.ErrorContext(ctx, "Error reading r body", "error", err.Error())
		h.encodeError(ctx, w, err)
		return
	}

	h.logger.InfoContext(ctx, "Request received", "r", req)

	request := h.parseRequest(req)

	res, err := h.service.Retrieve(ctx, request)
	if err != nil {
		h.logger.ErrorContext(ctx, "Error retrieving the message", "error", err.Error())
		h.encodeError(ctx, w, err)
		return
	}

	h.logger.InfoContext(ctx, "The operation was executed successfully")
	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(h.parseResponse(res))
	return
}

func (h *handler) parseResponse(res retrieve.Message) Response {
	response := Response{
		Response: res.Message,
	}
	return response
}

func (h *handler) parseRequest(req Request) retrieve.SpeechRequest {
	return retrieve.SpeechRequest{
		Method:  req.Option,
		Message: req.Speech,
	}
}

func (h *handler) encodeError(ctx context.Context, w http.ResponseWriter, err error) {
	var errorCode, description string
	description = err.Error()
	switch {
	case errors.Is(err, internal.ErrCouldNotCreateHTTPRequest):
		w.WriteHeader(http.StatusInternalServerError)
		errorCode = internal.CodeCouldNotCreateHTTPRequest
		description = internal.ErrCouldNotCreateHTTPRequest.Error()

	case errors.Is(err, internal.ErrMethodNotAllowed):
		w.WriteHeader(http.StatusMethodNotAllowed)
		errorCode = internal.CodeMethodNotAllowed
		description = internal.ErrMethodNotAllowed.Error()

	case errors.Is(err, internal.ErrExecuteMethodNotFound):
		w.WriteHeader(http.StatusInternalServerError)
		errorCode = internal.CodeExecuteMethodNotFound
		description = internal.ErrExecuteMethodNotFound.Error()

	default:
		w.WriteHeader(http.StatusInternalServerError)
		errorCode = internal.CodeDefault
		description = internal.ErrDefault.Error()
	}

	errResponse := ErrorResponse{
		ErrorCode:   errorCode,
		Description: description,
	}

	h.logger.ErrorContext(ctx, "Encoding error response", "response", errResponse)

	json.NewEncoder(w).Encode(errResponse)
}
