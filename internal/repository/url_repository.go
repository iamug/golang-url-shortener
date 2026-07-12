package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"url-shortener/internal/model"
)

type URLRepository struct {
	db *pgxpool.Pool
}

func NewURLRepository(db *pgxpool.Pool) *URLRepository {
	return &URLRepository{db: db}
}

func (r *URLRepository) Create(ctx context.Context, url *model.URL) error {
	_, err := r.db.Exec(ctx, `INSERT INTO urls (short_code, original_url) VALUES ($1, $2)`, url.ShortCode, url.OriginalURL)
	return err
}

func (r *URLRepository) FindByCode(ctx context.Context, shortCode string) (*model.URL, error) {
	row := r.db.QueryRow(ctx, `SELECT id, short_code, original_url FROM urls WHERE short_code = $1`, shortCode)

	var u model.URL

	err := row.Scan(&u.ID, &u.ShortCode, &u.OriginalURL)
	if err != nil {
		return nil, err
	}

	return &u, nil
}
