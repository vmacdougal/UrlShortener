package api

import (
	"context"
	"database/sql"
	"errors"
	"sync"

	"github.com/redis/go-redis/v9"

	"shorten/pkg/service"

)

type ApiService struct {
	DbURL string
	RedisURL string
	ShortenService *service.ShortenService
	mux  sync.Mutex
}

func (s *ApiService) HealthCheck(ctx context.Context) (HealthCheckRes, error) {
	db, err := sql.Open("postgres", s.DbURL)
	if err != nil {
		return &HealthCheckInternalServerError{}, errors.New("Could not connect to the database")
	}
	err = db.PingContext(ctx)
	if err != nil {
		return &HealthCheckInternalServerError{}, errors.New("Could not ping the database")
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:     s.RedisURL,
		Password: "", // no password
		DB:       0,  // use default DB
		Protocol: 2,
	})
	status := rdb.Ping(ctx)
	if status.Err() != nil {
		return &HealthCheckInternalServerError{}, errors.New("Could not ping the redis cache")
	}

	return &HealthCheckOK{}, nil
}

func (s *ApiService) ShortenURL(ctx context.Context, url *URL) (ShortenURLRes, error) {
	s.mux.Lock()
	defer s.mux.Unlock()
	shortened, err := s.ShortenService.Shorten(url.GetName())
	shortURL := URL{}
	shortURL.SetName(shortened)
	return &shortURL, err
}

func (s *ApiService) GetOriginalURL(ctx context.Context, url *URL) (*URL, error) {
	original, err := s.ShortenService.GetOriginalURL(url.GetName())
	originalURL := URL{}
	originalURL.SetName(original)
	return &originalURL, err
}
