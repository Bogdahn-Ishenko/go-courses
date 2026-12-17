package usecase

import (
	"context"
	"go-courses/domain"
	"strings"
)

type MovieRepository interface {
	GetByID(ctx context.Context, id int) (domain.Movie, error)
	GetLastMovie(ctx context.Context) (domain.Movie, error)
	GetAll(ctx context.Context) ([]domain.Movie, error)
	GetByIDs(ctx context.Context, ids []int) ([]domain.Movie, error)
}

type SearchCacheRepository interface {
	RebuildIndex(ctx context.Context, movies []domain.Movie) error
	SearchIDs(ctx context.Context, query string) ([]int, error)
	GetCachedSearch(ctx context.Context, query string) ([]domain.Movie, bool, error)
	SetCachedSearch(ctx context.Context, query string, movies []domain.Movie) error
}

type Service struct {
	repo  MovieRepository
	redis SearchCacheRepository
}

func New(repo MovieRepository, redis SearchCacheRepository) *Service {
	return &Service{
		repo:  repo,
		redis: redis,
	}
}

func (s *Service) BuildIndex(ctx context.Context) error {
	movies, err := s.repo.GetAll(ctx)
	if err != nil {
		return err
	}
	return s.redis.RebuildIndex(ctx, movies)
}

func (s *Service) SearchMovies(ctx context.Context, query string) ([]domain.Movie, error) {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return []domain.Movie{}, nil
	}

	cacheKey := strings.ToLower(trimmed)

	if cached, found, err := s.redis.GetCachedSearch(ctx, cacheKey); err == nil && found {
		return cached, nil
	}

	ids, err := s.redis.SearchIDs(ctx, trimmed)
	if err != nil {
		return nil, err
	}

	var movies []domain.Movie
	if len(ids) == 0 {
		movies = []domain.Movie{}
	} else {
		movies, err = s.repo.GetByIDs(ctx, ids)
		if err != nil {
			return nil, err
		}
	}

	_ = s.redis.SetCachedSearch(ctx, cacheKey, movies)

	return movies, nil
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
