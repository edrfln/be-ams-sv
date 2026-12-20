package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"be-ams-sv/internal/modules/article/model"
	"be-ams-sv/internal/modules/article/service"
)

type stubRepository struct {
	err    error
	status string
	limit  int
	offset int
}

var sample = model.Article{ID: 7, Title: "title", Content: "content", Category: "news", Status: "draft"}

func (s *stubRepository) Create(context.Context, model.ArticleRequest) (int64, error) {
	return 7, s.err
}

func (s *stubRepository) List(_ context.Context, status string, limit, offset int) ([]model.Article, int, error) {
	s.status, s.limit, s.offset = status, limit, offset
	return []model.Article{sample}, 42, s.err
}

func (s *stubRepository) Get(context.Context, int64) (model.Article, error)         { return sample, s.err }
func (s *stubRepository) Update(context.Context, int64, model.ArticleRequest) error { return s.err }
func (s *stubRepository) Delete(context.Context, int64) error                       { return s.err }

func send(repo service.ArticleRepository, method, path, body string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	NewArticleHandler(service.NewArticleService(repo)).RegisterRoutes(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func validRequest() model.ArticleRequest {
	return model.ArticleRequest{
		Title:    strings.Repeat("t", 20),
		Content:  strings.Repeat("c", 200),
		Category: "abc",
		Status:   "publish",
	}
}

func validBody(t *testing.T) string {
	t.Helper()
	b, err := json.Marshal(validRequest())
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestHandlerResponses(t *testing.T) {
	valid := validBody(t)
	article := `{"id":7,"title":"title","content":"content","category":"news","status":"draft"}`
	notFound := `{"code":"article_not_found","error":"Article not found"}`
	internal := `{"code":"internal_error","error":"Something went wrong. Please try again later"}`
	badJSON := `{"code":"invalid_json","error":"The request must be valid JSON"}`
	badID := `{"code":"invalid_id","error":"Article ID must be a positive number"}`
	badLimit := `{"code":"invalid_limit","error":"Limit must be between 1 and 100"}`
	badOffset := `{"code":"invalid_offset","error":"Offset must be 0 or more"}`

	tests := []struct {
		name     string
		repoErr  error
		method   string
		path     string
		body     string
		wantCode int
		wantBody string
	}{
		{"create", nil, "POST", "/article/", valid, 201, `{}`},
		{"create malformed", nil, "POST", "/article/", `{`, 400, badJSON},
		{"create empty body", nil, "POST", "/article/", ``, 400, badJSON},
		{"create wrong type", nil, "POST", "/article/", `{"title":1}`, 400, badJSON},
		{"create too large", nil, "POST", "/article/", `{"title":"` + strings.Repeat("a", maxBodyBytes) + `"}`, 413, `{"code":"body_too_large","error":"The request is too large"}`},
		{"create database error", errors.New("secret detail"), "POST", "/article/", valid, 500, internal},
		{"list", nil, "GET", "/article/10/0", "", 200, `[` + article + `]`},
		{"list limit 100", nil, "GET", "/article/100/0", "", 200, `[` + article + `]`},
		{"list limit 0", nil, "GET", "/article/0/0", "", 400, badLimit},
		{"list limit 101", nil, "GET", "/article/101/0", "", 400, badLimit},
		{"list limit text", nil, "GET", "/article/a/0", "", 400, badLimit},
		{"list offset negative", nil, "GET", "/article/10/-1", "", 400, badOffset},
		{"list offset text", nil, "GET", "/article/10/a", "", 400, badOffset},
		{"list unknown status", nil, "GET", "/article/10/0?status=old", "", 400, `{"code":"invalid_status","error":"Status must be one of: publish, draft, thrash"}`},
		{"get", nil, "GET", "/article/7", "", 200, article},
		{"get bad id", nil, "GET", "/article/abc", "", 400, badID},
		{"get id 0", nil, "GET", "/article/0", "", 400, badID},
		{"get missing", model.ErrNotFound, "GET", "/article/9", "", 404, notFound},
		{"update", nil, "PUT", "/article/7", valid, 200, `{}`},
		{"update bad id", nil, "PUT", "/article/abc", valid, 400, badID},
		{"update malformed", nil, "PUT", "/article/7", `{`, 400, badJSON},
		{"update missing", model.ErrNotFound, "PUT", "/article/9", valid, 404, notFound},
		{"delete", nil, "DELETE", "/article/7", "", 200, `{}`},
		{"delete bad id", nil, "DELETE", "/article/abc", "", 400, badID},
		{"delete missing", model.ErrNotFound, "DELETE", "/article/9", "", 404, notFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(&stubRepository{err: tt.repoErr}, tt.method, tt.path, tt.body)
			if rec.Code != tt.wantCode {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantCode)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.wantBody {
				t.Errorf("got body %s, want %s", got, tt.wantBody)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("got content type %q", got)
			}
		})
	}
}

func TestInvalidArticleReturnsFieldErrors(t *testing.T) {
	for _, target := range []struct{ method, path string }{{"POST", "/article/"}, {"PUT", "/article/7"}} {
		rec := send(&stubRepository{}, target.method, target.path, `{}`)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("%s: got status %d, want 422", target.method, rec.Code)
		}
		var body errorResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		for _, field := range []string{"title", "content", "category", "status"} {
			if body.Fields[field] != "This field is required" {
				t.Errorf("%s: got %q for %s", target.method, body.Fields[field], field)
			}
		}
	}
}

func TestCreateSetsLocation(t *testing.T) {
	rec := send(&stubRepository{}, "POST", "/article/", validBody(t))
	if got := rec.Header().Get("Location"); got != "/article/7" {
		t.Fatalf("got Location %q", got)
	}
}

func TestListPassesParametersAndTotal(t *testing.T) {
	repo := &stubRepository{}
	rec := send(repo, "GET", "/article/5/15?status=publish", "")
	if repo.limit != 5 || repo.offset != 15 || repo.status != "publish" {
		t.Fatalf("got limit %d, offset %d, status %q", repo.limit, repo.offset, repo.status)
	}
	if got := rec.Header().Get("X-Total-Count"); got != "42" {
		t.Fatalf("got X-Total-Count %q", got)
	}
}

func TestErrorsFollowAcceptLanguage(t *testing.T) {
	short := `{"title":"a","content":"a","category":"a","status":"old"}`
	long := `{"title":"` + strings.Repeat("a", 201) + `","content":"a","category":"a"}`
	tests := []struct {
		name, language, method, path, body, want string
	}{
		{"english fields", "en", "POST", "/article/", short,
			`{"code":"validation_failed","error":"Some fields need your attention","fields":{"category":"Please enter at least 3 characters","content":"Please enter at least 200 characters","status":"Please choose one of: publish, draft, thrash","title":"Please enter at least 20 characters"}}`},
		{"indonesian fields", "id-ID,id;q=0.9", "POST", "/article/", short,
			`{"code":"validation_failed","error":"Validasi gagal","fields":{"category":"Bagian ini setidaknya terdiri dari 3 karakter","content":"Bagian ini setidaknya terdiri dari 200 karakter","status":"Status yang tersedia adalah: publish, draft, thrash","title":"Bagian ini setidaknya terdiri dari 20 karakter"}}`},
		{"indonesian max and required", "id", "PUT", "/article/7", long,
			`{"code":"validation_failed","error":"Validasi gagal","fields":{"category":"Bagian ini setidaknya terdiri dari 3 karakter","content":"Bagian ini setidaknya terdiri dari 200 karakter","status":"Bagian ini wajib diisi","title":"Bagian ini tidak boleh lebih dari 200 karakter"}}`},
		{"indonesian limit", "id", "GET", "/article/0/0", "", `{"code":"invalid_limit","error":"Limit harus di antara 1 dan 100"}`},
		{"indonesian status filter", "id", "GET", "/article/10/0?status=old", "", `{"code":"invalid_status","error":"Status yang tersedia adalah: publish, draft, thrash"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			NewArticleHandler(service.NewArticleService(&stubRepository{})).RegisterRoutes(mux)
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Accept-Language", tt.language)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if got := strings.TrimSpace(rec.Body.String()); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestErrorsOnCancelledRequest(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode int
		wantLog  string
	}{
		{"cancelled query", context.Canceled, statusClientClosedRequest, ""},
		{"database error", errors.New("table is full"), http.StatusInternalServerError, "table is full"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })

			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			mux := http.NewServeMux()
			NewArticleHandler(service.NewArticleService(&stubRepository{err: tt.err})).RegisterRoutes(mux)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest("GET", "/article/10/0", nil).WithContext(ctx))

			if rec.Code != tt.wantCode {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantCode)
			}
			if tt.wantLog == "" && logs.Len() != 0 {
				t.Errorf("got log %q, want none", logs.String())
			}
			if !strings.Contains(logs.String(), tt.wantLog) {
				t.Errorf("got log %q, want it to contain %q", logs.String(), tt.wantLog)
			}
		})
	}
}
