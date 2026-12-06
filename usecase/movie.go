package usecase

import (
	"context"
	"errors"
	"go-courses/domain"
	"math"
)

type MovieClient interface {
	FetchMovie(ctx context.Context, id int) (domain.Movie, error)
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

	var response domain.LoadMoviesResponse = domain.LoadMoviesResponse{
		Movies: []domain.Movie{},
	}

	for j := from; j <= to; j++ {
		movie, err := s.client.FetchMovie(ctx, j)

		if err != nil {
			response.Errors = append(response.Errors, domain.MovieError{ID: j, Error: err.Error()})
		} else {
			response.Movies = append(response.Movies, movie)
		}
	}

	return response, nil
}

func (s *Service) LastMovie(ctx context.Context) (domain.Movie, error) {
	firstIndexMovie := 1

	lastMovie, err := s.client.FetchMovie(ctx, firstIndexMovie)

	if errors.Is(err, domain.ErrorMoviesNotFound) {
		return domain.Movie{}, err
	}

	if err != nil {
		return domain.Movie{}, err
	}

	low := firstIndexMovie
	high := 2

	for {
		movie, err := s.client.FetchMovie(ctx, high)

		if errors.Is(err, domain.ErrorMoviesNotFound) {
			break
		}

		if err != nil {
			return domain.Movie{}, err
		}

		lastMovie = movie
		low = high
		high *= 2
	}

	for low+1 < high {
		mid := int(math.Ceil(float64(low + (high-low)/2)))
		movie, err := s.client.FetchMovie(ctx, mid)

		if errors.Is(err, domain.ErrorMoviesNotFound) {
			high = mid
			continue
		}

		if err == nil {
			lastMovie = movie
			low = mid
		} else {
			return domain.Movie{}, err
		}
	}

	return lastMovie, nil
}
