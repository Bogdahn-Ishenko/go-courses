package syncer_test

import (
	"context"
	"errors"
	"testing"

	"go-courses/domain"
	"go-courses/syncer"
)

type stubFetcher struct {
	movies map[int]domain.Movie
	err    error
}

func (f *stubFetcher) FetchMovie(ctx context.Context, id int) (domain.Movie, error) {
	if f.err != nil {
		return domain.Movie{}, f.err
	}
	m, ok := f.movies[id]
	if !ok {
		return domain.Movie{}, domain.ErrorMoviesNotFound
	}
	return m, nil
}

type stubSaver struct {
	saved map[int]domain.Movie
	err   error
}

func (s *stubSaver) Save(ctx context.Context, m domain.Movie) error {
	if s.err != nil {
		return s.err
	}
	s.saved[m.Id] = m
	return nil
}

func TestSyncer_Sync(t *testing.T) {
	ctx := context.Background()

	fetcher := &stubFetcher{
		movies: map[int]domain.Movie{
			1: {Id: 1, Title: "Фильм 1"},
			2: {Id: 2, Title: "Фильм 2"},
			3: {Id: 3, Title: "Фильм 3"},
		},
	}
	saver := &stubSaver{saved: make(map[int]domain.Movie)}

	s := syncer.NewSyncer(fetcher, saver)
	if err := s.Sync(ctx); err != nil {
		t.Fatalf("Неожиданная ошибка при синхронизации: %v", err)
	}
	if len(saver.saved) != 3 || saver.saved[1].Title != "Фильм 1" || saver.saved[3].Title != "Фильм 3" {
		t.Fatalf("Неверный набор сохранённых фильмов: %+v", saver.saved)
	}

	emptySyncer := syncer.NewSyncer(&stubFetcher{movies: map[int]domain.Movie{}}, saver)
	if err := emptySyncer.Sync(ctx); err != nil {
		t.Fatalf("Ожидалось отсутствие ошибки при пустом каталоге, получено: %v", err)
	}

	fetchErrSyncer := syncer.NewSyncer(&stubFetcher{err: errors.New("Ошибка сети при обращении к стенду")}, saver)
	if err := fetchErrSyncer.Sync(ctx); err == nil {
		t.Fatal("Ожидалась ошибка при сбое получения фильма")
	}

	saveErrSyncer := syncer.NewSyncer(fetcher, &stubSaver{saved: map[int]domain.Movie{}, err: errors.New("Ошибка записи в базу данных")})
	if err := saveErrSyncer.Sync(ctx); err == nil {
		t.Fatal("Ожидалась ошибка при сбое сохранения фильма")
	}
}

func (s *stubSaver) GetAll(_ context.Context) ([]domain.Movie, error) {
	out := make([]domain.Movie, 0, len(s.saved))
	for _, m := range s.saved {
		out = append(out, m)
	}
	return out, nil
}
