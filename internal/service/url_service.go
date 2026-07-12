package service

import (
	"context"
	"math/rand"

	"url-shortener/internal/model"
	"url-shortener/internal/repository"

	"github.com/rs/zerolog/log"
)

type URLService struct {
	repo *repository.URLRepository
}

func NewURLService(repo *repository.URLRepository) *URLService {
	return &URLService{repo: repo}
}

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateShortCode(length int) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

func (s *URLService) Create(ctx context.Context, originalUrl string) (string, error) {

	shortCode := generateShortCode(8)

	url := model.URL{
		ShortCode:   shortCode,
		OriginalURL: originalUrl,
	}

	if err := s.repo.Create(ctx, &url); err != nil {
		log.Error().Err(err).Msg("Failed to create short URL")
		return "", err
	}

	return shortCode, nil
}

func (s *URLService) Resolve(ctx context.Context, shortCode string) (string, error) {

	url, err := s.repo.FindByCode(ctx, shortCode)
	if err != nil {
		return "", err
	}

	return url.OriginalURL, nil
}
