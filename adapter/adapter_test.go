package adapter_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-courses/adapter"
	"go-courses/domain"
)

func TestClient_FetchMovie(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/1/info.0.json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"id": 1,
				"title": "To Rome with Love",
				"year": 2012,
				"director": "Woody Allen",
				"genre": "романтическая комедия",
				"duration_minutes": 112,
				"wikidata_id": "Q29658",
				"poster_image_url": "https://example.com",
				"ratings": 7.5
			}`))
		case "/2/info.0.json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"id": 2,
				"title": "Solaris",
				"year": 1972,
				"director": "Andrei Tarkovsky"
			}`))
		case "/3/info.0.json":
			w.WriteHeader(http.StatusNotFound)
		case "/4/info.0.json":
			w.WriteHeader(http.StatusInternalServerError)
		case "/5/info.0.json":
			_, _ = w.Write([]byte(`{невалидный-json`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := adapter.New(srv.URL)
	ctx := context.Background()

	m1, err := client.FetchMovie(ctx, 1)
	if err != nil {
		t.Fatalf("Неожиданная ошибка: %v", err)
	}
	if m1.Title != "To Rome with Love" || m1.Genre == nil || *m1.Genre != "романтическая комедия" {
		t.Errorf("Неверные данные фильма 1: %+v", m1)
	}
	if m1.DurationMinutes == nil || *m1.DurationMinutes != 112 || m1.Ratings == nil || *m1.Ratings != 7.5 {
		t.Errorf("Неверные числовые опциональные поля: %+v", m1)
	}

	m2, err := client.FetchMovie(ctx, 2)
	if err != nil {
		t.Fatalf("Неожиданная ошибка для фильма без дополнительных полей: %v", err)
	}
	if m2.Genre != nil || m2.DurationMinutes != nil || m2.WikidataID != nil || m2.PosterImageURL != nil || m2.Ratings != nil {
		t.Errorf("Ожидались пустые (nil) опциональные поля, получено: %+v", m2)
	}

	_, err = client.FetchMovie(ctx, 3)
	if !errors.Is(err, domain.ErrorMoviesNotFound) {
		t.Errorf("Ожидалась ошибка domain.ErrorMoviesNotFound, получено: %v", err)
	}

	if _, err = client.FetchMovie(ctx, 4); err == nil {
		t.Error("Ожидалась ошибка при статусе ответа 500")
	}

	if _, err = client.FetchMovie(ctx, 5); err == nil {
		t.Error("Ожидалась ошибка при разборе некорректного JSON")
	}
}
