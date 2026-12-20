package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"be-ams-sv/internal/modules/article/model"
)

type fakeRepository struct {
	ArticleRepository
	saved *model.ArticleRequest
}

func (f *fakeRepository) Create(_ context.Context, req model.ArticleRequest) (int64, error) {
	f.saved = &req
	return 1, nil
}

func (f *fakeRepository) Update(_ context.Context, _ int64, req model.ArticleRequest) error {
	f.saved = &req
	return nil
}

func validRequest() model.ArticleRequest {
	return model.ArticleRequest{
		Title:    strings.Repeat("t", 20),
		Content:  strings.Repeat("c", 200),
		Category: "abc",
		Status:   "publish",
	}
}

func TestValidation(t *testing.T) {
	tests := []struct {
		name      string
		change    func(*model.ArticleRequest)
		wantField string
	}{
		{"shortest valid values", func(r *model.ArticleRequest) {}, ""},
		{"draft", func(r *model.ArticleRequest) { r.Status = "draft" }, ""},
		{"thrash", func(r *model.ArticleRequest) { r.Status = "thrash" }, ""},
		{"title missing", func(r *model.ArticleRequest) { r.Title = "" }, "title"},
		{"title 19", func(r *model.ArticleRequest) { r.Title = strings.Repeat("t", 19) }, "title"},
		{"title 200", func(r *model.ArticleRequest) { r.Title = strings.Repeat("t", 200) }, ""},
		{"title 201", func(r *model.ArticleRequest) { r.Title = strings.Repeat("t", 201) }, "title"},
		{"title only spaces", func(r *model.ArticleRequest) { r.Title = strings.Repeat(" ", 20) }, "title"},
		{"content missing", func(r *model.ArticleRequest) { r.Content = "" }, "content"},
		{"content 199", func(r *model.ArticleRequest) { r.Content = strings.Repeat("c", 199) }, "content"},
		{"content 16000 four-byte characters", func(r *model.ArticleRequest) { r.Content = strings.Repeat("😀", 16000) }, ""},
		{"content 16001", func(r *model.ArticleRequest) { r.Content = strings.Repeat("c", 16001) }, "content"},
		{"category missing", func(r *model.ArticleRequest) { r.Category = "" }, "category"},
		{"category 2", func(r *model.ArticleRequest) { r.Category = "ab" }, "category"},
		{"status missing", func(r *model.ArticleRequest) { r.Status = "" }, "status"},
		{"status unknown", func(r *model.ArticleRequest) { r.Status = "archived" }, "status"},
		{"status uppercase", func(r *model.ArticleRequest) { r.Status = "Publish" }, "status"},
	}

	actions := map[string]func(*ArticleService, model.ArticleRequest) error{
		"create": func(s *ArticleService, r model.ArticleRequest) error {
			_, err := s.Create(context.Background(), r)
			return err
		},
		"update": func(s *ArticleService, r model.ArticleRequest) error {
			return s.Update(context.Background(), 1, r)
		},
	}

	for action, call := range actions {
		for _, tt := range tests {
			t.Run(action+"/"+tt.name, func(t *testing.T) {
				req := validRequest()
				tt.change(&req)
				repo := &fakeRepository{}

				err := call(NewArticleService(repo), req)

				if tt.wantField == "" {
					if err != nil {
						t.Fatalf("unexpected error: %v", err)
					}
					if repo.saved == nil {
						t.Fatal("valid article was not saved")
					}
					return
				}
				var invalid *ValidationError
				if !errors.As(err, &invalid) {
					t.Fatalf("got error %v, want ValidationError", err)
				}
				if len(invalid.Fields) != 1 || invalid.Fields[tt.wantField].Key == "" {
					t.Fatalf("got fields %v, want only %q", invalid.Fields, tt.wantField)
				}
				if repo.saved != nil {
					t.Fatal("invalid article was saved")
				}
			})
		}
	}
}

func TestCreateTrimsSpaces(t *testing.T) {
	repo := &fakeRepository{}
	req := validRequest()
	req.Category = "  news  "

	if _, err := NewArticleService(repo).Create(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if repo.saved.Category != "news" {
		t.Fatalf("got category %q, want %q", repo.saved.Category, "news")
	}
}
