package usecase

import (
	"context"
	"go-courses/domain"
)

type MovieRepository interface {
	GetByID(ctx context.Context, id int) (domain.Movie, error)
	GetLastMovie(ctx context.Context) (domain.Movie, error)
}

type Service struct {
	repo MovieRepository
}

func New(repo MovieRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) LoadMovies(ctx context.Context, from int, to int) (domain.LoadMoviesResponse, error) {
	if from <= 0 || from > to {
		return domain.LoadMoviesResponse{}, domain.ErrorInvalidRange
	}

	response := domain.LoadMoviesResponse{
		Movies: []domain.Movie{},
	}

	for j := from; j <= to; j++ {
		movie, err := s.repo.GetByID(ctx, j)

		if err != nil {
			response.Errors = append(response.Errors, domain.MovieError{ID: j, Error: err.Error()})
		} else {
			response.Movies = append(response.Movies, movie)
		}
	}

	return response, nil
}

func (s *Service) LastMovie(ctx context.Context) (domain.Movie, error) {
	return s.repo.GetLastMovie(ctx)
}