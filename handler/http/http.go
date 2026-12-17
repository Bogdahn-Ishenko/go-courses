package http

import (
	"context"
	"encoding/json"
	"errors"
	"go-courses/domain"
	"net/http"
	"strconv"
	"strings"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

type MovieUsecase interface {
	LoadMovies(ctx context.Context, from int, to int) (domain.LoadMoviesResponse, error)
	LastMovie(ctx context.Context) (domain.Movie, error)
	SearchMovies(ctx context.Context, query string) ([]domain.Movie, error)
}

type movieResponse struct {
	Id       int    `json:"id"`
	Title    string `json:"title"`
	Year     int    `json:"year"`
	Director string `json:"director"`
}

type MovieHandler struct {
	us MovieUsecase
}

func NewMovieHandler(us MovieUsecase) http.Handler {

	h := &MovieHandler{us: us}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /load-movies", h.load_movies)
	mux.HandleFunc("GET /last-movie", h.last_movie)
	mux.HandleFunc("GET /search", h.search_movies)
	mux.Handle("/swagger/", httpSwagger.Handler())

	return mux
}

// @Summary Загрузить список фильмов
// @Produce json
// @Param from query int true "Начальный ID фильма"
// @Param to query int true "Конечный ID фильма"
// @Success 200 {array} movieResponse
// @Failure 400 {string} string "Некорректные параметры"
// @Failure 502 {string} string "Сервер недоступен"
// @Router /load-movies [get]
func (h *MovieHandler) load_movies(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, domain.ErrorMethodNotAllowed.Error(), http.StatusMethodNotAllowed)
		return
	}

	from, err := strconv.Atoi(r.URL.Query().Get("from"))

	if err != nil {
		http.Error(w, domain.ErrorInvalidQueryFromParam.Error(), http.StatusBadRequest)
		return
	}

	to, err := strconv.Atoi(r.URL.Query().Get("to"))

	if err != nil {
		http.Error(w, domain.ErrorInvalidQueryToParam.Error(), http.StatusBadRequest)
		return
	}

	if from <= 0 || from > to {
		http.Error(w, domain.ErrorInvalidRange.Error(), http.StatusBadRequest)
		return
	}

	response, err := h.us.LoadMovies(r.Context(), from, to)

	if errors.Is(err, domain.ErrorInvalidRange) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	out := make([]movieResponse, 0, len(response.Movies))
	for _, m := range response.Movies {
		out = append(out, movieResponse{
			Id:       m.Id,
			Title:    m.Title,
			Year:     m.Year,
			Director: m.Director,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

// @Summary Загрузить последний фильм
// @Produce json
// @Success 200 {object} movieResponse
// @Failure 404 {string} string "Фильмы отсутствуют"
// @Failure 502 {string} string "Сервер недоступен"
// @Router /last-movie [get]
func (h *MovieHandler) last_movie(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, domain.ErrorMethodNotAllowed.Error(), http.StatusMethodNotAllowed)
		return
	}

	response, err := h.us.LastMovie(r.Context())

	if errors.Is(err, domain.ErrorMoviesNotFound) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	out := movieResponse{
		Id:       response.Id,
		Title:    response.Title,
		Year:     response.Year,
		Director: response.Director,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

// @Summary Поиск фильмов
// @Produce json
// @Param q query string true "Поисковый запрос"
// @Success 200 {array} movieResponse
// @Failure 400 {string} string "Пустой поисковый запрос"
// @Failure 500 {string} string "Внутренняя ошибка сервера"
// @Router /search [get]
func (h *MovieHandler) search_movies(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, domain.ErrorMethodNotAllowed.Error(), http.StatusMethodNotAllowed)
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		http.Error(w, "query parameter 'q' must not be empty", http.StatusBadRequest)
		return
	}

	movies, err := h.us.SearchMovies(r.Context(), q)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	out := make([]movieResponse, 0, len(movies))
	for _, m := range movies {
		out = append(out, movieResponse{
			Id:       m.Id,
			Title:    m.Title,
			Year:     m.Year,
			Director: m.Director,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}
