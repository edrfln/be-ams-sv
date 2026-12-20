package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"be-ams-sv/internal/intl"
	"be-ams-sv/internal/modules/article/model"
	"be-ams-sv/internal/modules/article/service"
)

const (
	maxBodyBytes = 1 << 20
	maxLimit     = 100
)

var statuses = []string{"publish", "draft", "thrash"}

type ArticleHandler struct {
	service *service.ArticleService
}

func NewArticleHandler(service *service.ArticleService) *ArticleHandler {
	return &ArticleHandler{service: service}
}

func (h *ArticleHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /article/{$}", h.create)
	mux.HandleFunc("GET /article/{limit}/{offset}", h.list)
	mux.HandleFunc("GET /article/{id}", h.get)
	mux.HandleFunc("PUT /article/{id}", h.update)
	mux.HandleFunc("DELETE /article/{id}", h.delete)
}

func (h *ArticleHandler) create(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeRequest(w, r)
	if !ok {
		return
	}
	id, err := h.service.Create(r.Context(), req)
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/article/%d", id))
	writeJSON(w, http.StatusCreated, struct{}{})
}

func (h *ArticleHandler) list(w http.ResponseWriter, r *http.Request) {
	limit, err := strconv.Atoi(r.PathValue("limit"))
	if err != nil || limit < 1 || limit > maxLimit {
		writeMessage(w, r, http.StatusBadRequest, intl.InvalidLimit, maxLimit)
		return
	}
	offset, err := strconv.Atoi(r.PathValue("offset"))
	if err != nil || offset < 0 {
		writeMessage(w, r, http.StatusBadRequest, intl.InvalidOffset)
		return
	}
	status := r.URL.Query().Get("status")
	if status != "" && !slices.Contains(statuses, status) {
		writeMessage(w, r, http.StatusBadRequest, intl.InvalidStatus, strings.Join(statuses, ", "))
		return
	}

	articles, total, err := h.service.List(r.Context(), status, limit, offset)
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.Header().Set("X-Total-Count", strconv.Itoa(total))
	writeJSON(w, http.StatusOK, articles)
}

func (h *ArticleHandler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	article, err := h.service.Get(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, article)
}

func (h *ArticleHandler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	req, ok := decodeRequest(w, r)
	if !ok {
		return
	}
	if err := h.service.Update(r.Context(), id, req); err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, struct{}{})
}

func (h *ArticleHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	if err := h.service.Delete(r.Context(), id); err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, struct{}{})
}

func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeMessage(w, r, http.StatusBadRequest, intl.InvalidID)
		return 0, false
	}
	return id, true
}

func decodeRequest(w http.ResponseWriter, r *http.Request) (model.ArticleRequest, bool) {
	var req model.ArticleRequest
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&req)
	if err == nil {
		return req, true
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeMessage(w, r, http.StatusRequestEntityTooLarge, intl.BodyTooLarge)
		return req, false
	}
	writeMessage(w, r, http.StatusBadRequest, intl.InvalidJSON)
	return req, false
}
