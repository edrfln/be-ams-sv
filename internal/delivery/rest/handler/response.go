package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"be-ams-sv/internal/intl"
	"be-ams-sv/internal/modules/article/model"
	"be-ams-sv/internal/modules/article/service"
)

const statusClientClosedRequest = 499

type errorResponse struct {
	Code   intl.Key          `json:"code"`
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var invalid *service.ValidationError
	switch {
	case errors.As(err, &invalid):
		loc := localizer(r)
		fields := make(map[string]string, len(invalid.Fields))
		for name, field := range invalid.Fields {
			fields[name] = loc.Text(field.Key, field.Args...)
		}
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{
			Code:   intl.ValidationFailed,
			Error:  loc.Text(intl.ValidationFailed),
			Fields: fields,
		})
	case errors.Is(err, model.ErrNotFound):
		writeMessage(w, r, http.StatusNotFound, intl.ArticleNotFound)
	case errors.Is(err, context.Canceled) && r.Context().Err() != nil:
		w.WriteHeader(statusClientClosedRequest)
	default:
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		writeMessage(w, r, http.StatusInternalServerError, intl.InternalError)
	}
}

func writeMessage(w http.ResponseWriter, r *http.Request, status int, key intl.Key, args ...any) {
	writeJSON(w, status, errorResponse{Code: key, Error: localizer(r).Text(key, args...)})
}

func localizer(r *http.Request) intl.Localizer {
	return intl.FromHeader(r.Header.Get("Accept-Language"))
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("write response", "error", err)
	}
}
