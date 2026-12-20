package service

import (
	"context"
	"errors"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"

	"be-ams-sv/internal/intl"
	"be-ams-sv/internal/modules/article/model"
)

type ArticleRepository interface {
	Create(ctx context.Context, req model.ArticleRequest) (int64, error)
	List(ctx context.Context, status string, limit, offset int) ([]model.Article, int, error)
	Get(ctx context.Context, id int64) (model.Article, error)
	Update(ctx context.Context, id int64, req model.ArticleRequest) error
	Delete(ctx context.Context, id int64) error
}

type FieldError struct {
	Key  intl.Key
	Args []any
}

type ValidationError struct {
	Fields map[string]FieldError
}

func (e *ValidationError) Error() string {
	return "validation failed"
}

type ArticleService struct {
	repo     ArticleRepository
	validate *validator.Validate
}

func NewArticleService(repo ArticleRepository) *ArticleService {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		return f.Tag.Get("json")
	})
	return &ArticleService{repo: repo, validate: v}
}

func (s *ArticleService) Create(ctx context.Context, req model.ArticleRequest) (int64, error) {
	req, err := s.check(req)
	if err != nil {
		return 0, err
	}
	return s.repo.Create(ctx, req)
}

func (s *ArticleService) Update(ctx context.Context, id int64, req model.ArticleRequest) error {
	req, err := s.check(req)
	if err != nil {
		return err
	}
	return s.repo.Update(ctx, id, req)
}

func (s *ArticleService) List(ctx context.Context, status string, limit, offset int) ([]model.Article, int, error) {
	return s.repo.List(ctx, status, limit, offset)
}

func (s *ArticleService) Get(ctx context.Context, id int64) (model.Article, error) {
	return s.repo.Get(ctx, id)
}

func (s *ArticleService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *ArticleService) check(req model.ArticleRequest) (model.ArticleRequest, error) {
	req.Title = strings.TrimSpace(req.Title)
	req.Content = strings.TrimSpace(req.Content)
	req.Category = strings.TrimSpace(req.Category)
	req.Status = strings.TrimSpace(req.Status)

	err := s.validate.Struct(req)
	if err == nil {
		return req, nil
	}

	var invalid validator.ValidationErrors
	if !errors.As(err, &invalid) {
		return req, err
	}
	fields := make(map[string]FieldError)
	for _, fe := range invalid {
		fields[fe.Field()] = fieldError(fe)
	}
	return req, &ValidationError{Fields: fields}
}

func fieldError(fe validator.FieldError) FieldError {
	switch fe.Tag() {
	case "required":
		return FieldError{Key: intl.Required}
	case "min":
		return FieldError{Key: intl.Min, Args: []any{fe.Param()}}
	case "max":
		return FieldError{Key: intl.Max, Args: []any{fe.Param()}}
	case "oneof":
		return FieldError{Key: intl.OneOf, Args: []any{strings.ReplaceAll(fe.Param(), " ", ", ")}}
	default:
		return FieldError{Key: intl.Invalid}
	}
}
