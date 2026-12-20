package syncer

import (
	"context"
	"errors"
	"fmt"
	"go-courses/domain"
	"math"
)

type MovieFetcher interface {
	FetchMovie(ctx context.Context, id int) (domain.Movie, error)
}

type MovieSaver interface {
	Save(ctx context.Context, m domain.Movie) error
}

type Syncer struct {
	fetcher MovieFetcher
	repo    MovieSaver
}

func NewSyncer(fetcher MovieFetcher, repo MovieSaver) *Syncer {
	return &Syncer{
		fetcher: fetcher,
		repo:    repo,
	}
}

func (s *Syncer) Sync(ctx context.Context) error {
	lastID, err := s.findLastMovieID(ctx)
	if err != nil {
		if errors.Is(err, domain.ErrorMoviesNotFound) {
			return nil
		}
		return fmt.Errorf("find last movie id: %w", err)
	}

	startID := 1
	if p, ok := s.repo.(interface {
		GetAll(context.Context) ([]domain.Movie, error)
	}); ok {
		if all, err := p.GetAll(ctx); err == nil {
			for _, m := range all {
				if (m.Genre != nil || m.Ratings != nil) && m.Id >= startID {
					startID = m.Id + 1
				}
			}
		}
	}

	for id := startID; id <= lastID; id++ {
		movie, err := s.fetcher.FetchMovie(ctx, id)
		if err != nil {
			if errors.Is(err, domain.ErrorMoviesNotFound) {
				continue
			}
			return fmt.Errorf("fetch movie %d: %w", id, err)
		}

		if err := s.repo.Save(ctx, movie); err != nil {
			return fmt.Errorf("save movie %d: %w", id, err)
		}
	}

	return nil
}

func (s *Syncer) findLastMovieID(ctx context.Context) (int, error) {
	firstIndexMovie := 1

	_, err := s.fetcher.FetchMovie(ctx, firstIndexMovie)
	if err != nil {
		return 0, err
	}

	low := firstIndexMovie
	high := 2

	for {
		_, err := s.fetcher.FetchMovie(ctx, high)
		if errors.Is(err, domain.ErrorMoviesNotFound) {
			break
		}
		if err != nil {
			return 0, err
		}
		low = high
		high *= 2
	}

	for low+1 < high {
		mid := int(math.Ceil(float64(low + (high-low)/2)))
		_, err := s.fetcher.FetchMovie(ctx, mid)

		if errors.Is(err, domain.ErrorMoviesNotFound) {
			high = mid
			continue
		}

		if err == nil {
			low = mid
		} else {
			return 0, err
		}
	}

	return low, nil
}
