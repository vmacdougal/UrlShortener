package api

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"github.com/redis/go-redis/v9"

	"retrieve/pkg/service"
)

type ApiService struct {
	Log            *slog.Logger
	DbURL          string
	RedisURL       string
	RetrieveService *service.RetrieveService
}

func (s *ApiService) HealthCheck(ctx context.Context) (HealthCheckRes, error) {
	s.Log.Info("retriever health check " + s.DbURL)
	db, err := sql.Open("postgres", s.DbURL)
	if err != nil {
		s.Log.Error(err.Error())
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

func (s *ApiService) GetOriginalURL(ctx context.Context, url *URL) (*URL, error) {
	original, err := s.RetrieveService.GetOriginalURL(url.GetName())
	originalURL := URL{}
	originalURL.SetName(original)
	return &originalURL, err
}
