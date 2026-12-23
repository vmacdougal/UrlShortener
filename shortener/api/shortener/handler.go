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
	Pets map[int64]Pet
	DbURL string
	RedisURL string
	ShortenService *service.ShortenService
	id   int64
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
	shortened, err := s.ShortenService.Shorten(url.GetName())
	shortURL := URL{}
	shortURL.SetName(shortened)
	return &shortURL, err
}

func (p *ApiService) AddPet(ctx context.Context, req *Pet) (*Pet, error) {
	p.mux.Lock()
	defer p.mux.Unlock()

	p.Pets[p.id] = *req
	p.id++
	return req, nil
}

func (p *ApiService) DeletePet(ctx context.Context, params DeletePetParams) error {
	p.mux.Lock()
	defer p.mux.Unlock()

	delete(p.Pets, params.PetId)
	return nil
}

func (p *ApiService) GetPetById(ctx context.Context, params GetPetByIdParams) (GetPetByIdRes, error) {
	p.mux.Lock()
	defer p.mux.Unlock()

	pet, ok := p.Pets[params.PetId]
	if !ok {
		// Return Not Found.
		return &GetPetByIdNotFound{}, nil
	}
	return &pet, nil
}

func (p *ApiService) UpdatePet(ctx context.Context, params UpdatePetParams) error {
	p.mux.Lock()
	defer p.mux.Unlock()

	pet := p.Pets[params.PetId]
	pet.Status = params.Status
	if val, ok := params.Name.Get(); ok {
		pet.Name = val
	}
	p.Pets[params.PetId] = pet

	return nil
}
