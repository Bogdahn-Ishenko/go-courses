package http_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	_ "go-courses/docs"
	"go-courses/domain"
	httpHandler "go-courses/handler/http"
)

type stubMovieUsecase struct {
	movies      []domain.Movie
	lastMovie   domain.Movie
	loadResp    domain.LoadMoviesResponse
	searchErr   error
	loadErr     error
	lastMovieEr error
}

func (s *stubMovieUsecase) LoadMovies(ctx context.Context, from int, to int) (domain.LoadMoviesResponse, error) {
	return s.loadResp, s.loadErr
}

func (s *stubMovieUsecase) LastMovie(ctx context.Context) (domain.Movie, error) {
	return s.lastMovie, s.lastMovieEr
}

func (s *stubMovieUsecase) SearchMovies(ctx context.Context, query string) ([]domain.Movie, error) {
	if s.searchErr != nil {
		return nil, s.searchErr
	}
	return s.movies, nil
}

func TestHTTPHandler_HTMLPages(t *testing.T) {
	genre := "фантастика"
	uc := &stubMovieUsecase{
		movies: []domain.Movie{
			{Id: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky", Genre: &genre},
		},
	}
	h := httpHandler.NewMovieHandler(uc)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("GET / неожиданный статус=%d content-type=%s", rec.Code, rec.Header().Get("Content-Type"))
	}
	if !strings.Contains(rec.Body.String(), `action="/results"`) || !strings.Contains(rec.Body.String(), `name="q"`) {
		t.Fatalf("GET / в ответе отсутствует форма поиска: %s", rec.Body.String())
	}

	recNotFound := httptest.NewRecorder()
	h.ServeHTTP(recNotFound, httptest.NewRequest(http.MethodGet, "/unknown", nil))
	if recNotFound.Code != http.StatusNotFound {
		t.Fatalf("GET /unknown ожидался статус 404, получено: %d", recNotFound.Code)
	}

	recRes := httptest.NewRecorder()
	h.ServeHTTP(recRes, httptest.NewRequest(http.MethodGet, "/results?q=Solaris", nil))
	if recRes.Code != http.StatusOK || !strings.Contains(recRes.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("GET /results неожиданный статус=%d", recRes.Code)
	}
	if !strings.Contains(recRes.Body.String(), "Solaris") || !strings.Contains(recRes.Body.String(), "Andrei Tarkovsky") {
		t.Fatalf("GET /results в ответе отсутствует информация о фильме: %s", recRes.Body.String())
	}

	uc.movies = []domain.Movie{}
	recEmpty := httptest.NewRecorder()
	h.ServeHTTP(recEmpty, httptest.NewRequest(http.MethodGet, "/results?q=Неизвестный", nil))
	if recEmpty.Code != http.StatusOK || !strings.Contains(recEmpty.Body.String(), "фильмы не найдены") {
		t.Fatalf("GET /results неожиданное отображение пустого результата: %s", recEmpty.Body.String())
	}

	uc.searchErr = errors.New("Ошибка поиска")
	recErr := httptest.NewRecorder()
	h.ServeHTTP(recErr, httptest.NewRequest(http.MethodGet, "/results?q=Solaris", nil))
	if recErr.Code != http.StatusInternalServerError {
		t.Fatalf("GET /results ожидался статус 500 при ошибке, получено: %d", recErr.Code)
	}
}

func TestHTTPHandler_JSONEndpoints(t *testing.T) {
	uc := &stubMovieUsecase{
		movies:    []domain.Movie{{Id: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky"}},
		lastMovie: domain.Movie{Id: 2, Title: "Stalker", Year: 1979, Director: "Andrei Tarkovsky"},
		loadResp: domain.LoadMoviesResponse{
			Movies: []domain.Movie{{Id: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky"}},
		},
	}
	h := httpHandler.NewMovieHandler(uc)

	recSearch := httptest.NewRecorder()
	h.ServeHTTP(recSearch, httptest.NewRequest(http.MethodGet, "/search?q=Solaris", nil))
	if recSearch.Code != http.StatusOK {
		t.Fatalf("GET /search ожидался статус 200, получено: %d", recSearch.Code)
	}
	var searched []map[string]any
	if err := json.Unmarshal(recSearch.Body.Bytes(), &searched); err != nil || len(searched) != 1 {
		t.Fatalf("GET /search некорректный JSON: %v", err)
	}

	recSearchEmpty := httptest.NewRecorder()
	h.ServeHTTP(recSearchEmpty, httptest.NewRequest(http.MethodGet, "/search?q=", nil))
	if recSearchEmpty.Code != http.StatusBadRequest {
		t.Fatalf("GET /search при пустом q ожидался статус 400, получено: %d", recSearchEmpty.Code)
	}

	recLoad := httptest.NewRecorder()
	h.ServeHTTP(recLoad, httptest.NewRequest(http.MethodGet, "/load-movies?from=1&to=1", nil))
	if recLoad.Code != http.StatusOK {
		t.Fatalf("GET /load-movies ожидался статус 200, получено: %d", recLoad.Code)
	}

	recLoadBad := httptest.NewRecorder()
	h.ServeHTTP(recLoadBad, httptest.NewRequest(http.MethodGet, "/load-movies?from=abc&to=1", nil))
	if recLoadBad.Code != http.StatusBadRequest {
		t.Fatalf("GET /load-movies при нечисловом from ожидался статус 400, получено: %d", recLoadBad.Code)
	}

	recLoadRange := httptest.NewRecorder()
	h.ServeHTTP(recLoadRange, httptest.NewRequest(http.MethodGet, "/load-movies?from=5&to=1", nil))
	if recLoadRange.Code != http.StatusBadRequest {
		t.Fatalf("GET /load-movies при неверном диапазоне ожидался статус 400, получено: %d", recLoadRange.Code)
	}

	recLast := httptest.NewRecorder()
	h.ServeHTTP(recLast, httptest.NewRequest(http.MethodGet, "/last-movie", nil))
	if recLast.Code != http.StatusOK {
		t.Fatalf("GET /last-movie ожидался статус 200, получено: %d", recLast.Code)
	}

	uc.lastMovieEr = domain.ErrorMoviesNotFound
	recLastNotFound := httptest.NewRecorder()
	h.ServeHTTP(recLastNotFound, httptest.NewRequest(http.MethodGet, "/last-movie", nil))
	if recLastNotFound.Code != http.StatusNotFound {
		t.Fatalf("GET /last-movie ожидался статус 404, получено: %d", recLastNotFound.Code)
	}
}

func TestHTTPHandler_ErrorsAndSwagger(t *testing.T) {
	uc := &stubMovieUsecase{
		loadErr:     errors.New("Ошибка загрузки"),
		lastMovieEr: errors.New("Ошибка получения последнего фильма"),
		searchErr:   errors.New("Ошибка поиска"),
	}
	h := httpHandler.NewMovieHandler(uc)

	for _, path := range []string{"/load-movies?from=1&to=2", "/last-movie", "/search?q=test"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code < 500 {
			t.Fatalf("Для %s ожидался статус 5xx, получено: %d", path, rec.Code)
		}
	}

	recSwagger := httptest.NewRecorder()
	h.ServeHTTP(recSwagger, httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil))
	if recSwagger.Code != http.StatusOK {
		t.Fatalf("GET /swagger/doc.json ожидался статус 200, получено: %d", recSwagger.Code)
	}
}
