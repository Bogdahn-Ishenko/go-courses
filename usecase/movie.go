package usecase

import (
	"context"
	"go-curses/task4/domain"
)

type MovieClient interface {
	FetchMoviesRange(ctx context.Context, from int, to int) domain.LoadMoviesResponse
	FindLastMovie(ctx context.Context) (domain.Movie, error)
}

type Service struct {
	client MovieClient
}

func New(client MovieClient) *Service {
	return &Service{client: client}
}

func (s *Service) LoadMovies(ctx context.Context, from int, to int) (domain.LoadMoviesResponse, error) {
	if from <= 0 || from > to {
		return domain.LoadMoviesResponse{}, domain.ErrorInvalidRange
	}

	return s.client.FetchMoviesRange(ctx, from, to), nil
}

func (s *Service) LastMovie(ctx context.Context) (domain.Movie, error) {
	return s.client.FindLastMovie(ctx)
}
