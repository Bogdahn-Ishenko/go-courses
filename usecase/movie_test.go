package usecase_test

import (
	"context"
	"errors"
	"testing"

	"go-courses/domain"
	"go-courses/usecase"
)

type stubRepo struct {
	data map[int]domain.Movie
	fail error
}

func (s *stubRepo) GetByID(_ context.Context, id int) (domain.Movie, error) {
	if s.fail != nil {
		return domain.Movie{}, s.fail
	}
	item, ok := s.data[id]
	if !ok {
		return domain.Movie{}, domain.ErrorMoviesNotFound
	}
	return item, nil
}

func (s *stubRepo) GetLastMovie(_ context.Context) (domain.Movie, error) {
	if s.fail != nil {
		return domain.Movie{}, s.fail
	}
	var latest domain.Movie
	for _, item := range s.data {
		if item.Id > latest.Id {
			latest = item
		}
	}
	if latest.Id == 0 {
		return domain.Movie{}, domain.ErrorMoviesNotFound
	}
	return latest, nil
}

func (s *stubRepo) GetAll(_ context.Context) ([]domain.Movie, error) {
	if s.fail != nil {
		return nil, s.fail
	}
	list := make([]domain.Movie, 0, len(s.data))
	for _, item := range s.data {
		list = append(list, item)
	}
	return list, nil
}

func (s *stubRepo) GetByIDs(_ context.Context, ids []int) ([]domain.Movie, error) {
	if s.fail != nil {
		return nil, s.fail
	}
	var list []domain.Movie
	for _, id := range ids {
		if item, ok := s.data[id]; ok {
			list = append(list, item)
		}
	}
	return list, nil
}

type stubCache struct {
	built bool
	ids   []int
	saved map[string][]domain.Movie
	fail  error
}

func (c *stubCache) RebuildIndex(_ context.Context, _ []domain.Movie) error {
	if c.fail != nil {
		return c.fail
	}
	c.built = true
	return nil
}

func (c *stubCache) SearchIDs(_ context.Context, _ string) ([]int, error) {
	if c.fail != nil {
		return nil, c.fail
	}
	return c.ids, nil
}

func (c *stubCache) GetCachedSearch(_ context.Context, q string) ([]domain.Movie, bool, error) {
	if c.fail != nil {
		return nil, false, c.fail
	}
	val, ok := c.saved[q]
	return val, ok, nil
}

func (c *stubCache) SetCachedSearch(_ context.Context, q string, items []domain.Movie) error {
	if c.fail != nil {
		return c.fail
	}
	c.saved[q] = items
	return nil
}

func TestMovieUsecase(t *testing.T) {
	ctx := context.Background()
	db := &stubRepo{
		data: map[int]domain.Movie{
			1: {Id: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky"},
			3: {Id: 3, Title: "Stalker", Year: 1979, Director: "Andrei Tarkovsky"},
		},
	}
	cache := &stubCache{
		ids:   []int{1},
		saved: make(map[string][]domain.Movie),
	}

	uc := usecase.New(db, cache)

	if err := uc.BuildIndex(ctx); err != nil || !cache.built {
		t.Fatalf("Ошибка построения индекса: %v", err)
	}

	blank, err := uc.SearchMovies(ctx, "   ")
	if err != nil || len(blank) != 0 {
		t.Fatalf("Ожидался пустой ответ для пробельного запроса: %v, %v", blank, err)
	}

	found, err := uc.SearchMovies(ctx, "Solaris")
	if err != nil || len(found) != 1 || found[0].Id != 1 {
		t.Fatalf("Ожидался фильм с id=1 при промахе кэша: %+v, %v", found, err)
	}

	fromCache, err := uc.SearchMovies(ctx, "solaris")
	if err != nil || len(fromCache) != 1 || fromCache[0].Id != 1 {
		t.Fatalf("Ожидался фильм с id=1 из кэша: %+v, %v", fromCache, err)
	}

	batch, err := uc.LoadMovies(ctx, 1, 3)
	if err != nil || len(batch.Movies) != 2 || len(batch.Errors) != 1 {
		t.Fatalf("Неверный результат LoadMovies: %+v, %v", batch, err)
	}

	if _, err := uc.LoadMovies(ctx, 5, 2); !errors.Is(err, domain.ErrorInvalidRange) {
		t.Fatalf("Ожидалась ошибка ErrorInvalidRange, получено: %v", err)
	}

	last, err := uc.LastMovie(ctx)
	if err != nil || last.Id != 3 {
		t.Fatalf("Ожидался последний фильм с id=3: %+v, %v", last, err)
	}

	db.fail = errors.New("Сбой БД")
	if _, err := uc.LastMovie(ctx); err == nil {
		t.Fatal("Ожидалась ошибка при сбое БД в LastMovie")
	}
	if err := uc.BuildIndex(ctx); err == nil {
		t.Fatal("Ожидалась ошибка при сбое БД в BuildIndex")
	}

	db.fail = nil
	cache.fail = errors.New("Сбой Redis")
	if _, err := uc.SearchMovies(ctx, "Stalker"); err == nil {
		t.Fatal("Ожидалась ошибка при сбое Redis в SearchMovies")
	}
}
