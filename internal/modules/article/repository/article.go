package repository

import (
	"context"
	"database/sql"
	"errors"

	"be-ams-sv/internal/modules/article/model"
)

type ArticleRepository struct {
	db *sql.DB
}

func NewArticleRepository(db *sql.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func (r *ArticleRepository) Create(ctx context.Context, req model.ArticleRequest) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO posts (title, content, category, status) VALUES (?, ?, ?, ?)",
		req.Title, req.Content, req.Category, req.Status)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *ArticleRepository) List(ctx context.Context, status string, limit, offset int) ([]model.Article, int, error) {
	where := ""
	args := []any{}
	if status != "" {
		where = " WHERE status = ?"
		args = append(args, status)
	}

	var total int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM posts"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx,
		"SELECT id, title, content, category, status FROM posts"+where+" ORDER BY id DESC LIMIT ? OFFSET ?",
		append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	articles := make([]model.Article, 0) // nil would encode as null
	for rows.Next() {
		var a model.Article
		if err := rows.Scan(&a.ID, &a.Title, &a.Content, &a.Category, &a.Status); err != nil {
			return nil, 0, err
		}
		articles = append(articles, a)
	}
	return articles, total, rows.Err()
}

func (r *ArticleRepository) Get(ctx context.Context, id int64) (model.Article, error) {
	var a model.Article
	err := r.db.QueryRowContext(ctx,
		"SELECT id, title, content, category, status FROM posts WHERE id = ?", id).
		Scan(&a.ID, &a.Title, &a.Content, &a.Category, &a.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Article{}, model.ErrNotFound
	}
	return a, err
}

func (r *ArticleRepository) Update(ctx context.Context, id int64, req model.ArticleRequest) error {
	res, err := r.db.ExecContext(ctx,
		"UPDATE posts SET title = ?, content = ?, category = ?, status = ? WHERE id = ?",
		req.Title, req.Content, req.Category, req.Status, id)
	if err != nil {
		return err
	}
	return requireRow(res)
}

func (r *ArticleRepository) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM posts WHERE id = ?", id)
	if err != nil {
		return err
	}
	return requireRow(res)
}

func requireRow(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}
