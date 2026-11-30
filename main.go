package main

import (
	"encoding/json"
	"errors"
	"go-curses/task3/client"
	"go-curses/task3/grpcserver"
	moviepb "go-curses/task3/proto"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"

	_ "go-curses/task3/docs"

	httpSwagger "github.com/swaggo/http-swagger/v2"
	"google.golang.org/grpc"
)

// @title Movies API
// @version 1.0
// @description API для получения фильмов.
// @BasePath /
// @host localhost:8080
func main () {
	
	http_addr := os.Getenv("HTTP_ADDR")
	movie_base_url := os.Getenv("MOVIE_BASE_URL")
	grpc_addr := os.Getenv("GRPC_ADDR")

	if http_addr == "" {
		http_addr = ":8080"
	}
	if grpc_addr == "" {
		grpc_addr = ":9090"
	}
	
	if movie_base_url == "" {
		movie_base_url = "https://homeworksite.site"
	}

	h := &MovieHandler{baseURL: movie_base_url}
	s := &grpcserver.Server{BaseURL: movie_base_url}

	lis, err := net.Listen("tcp", grpc_addr)
	
	if err != nil {
		log.Fatal(err)
	}
	
	grpcServer := grpc.NewServer()
	moviepb.RegisterMovieServiceServer(grpcServer, s)

	go func () {
		err := grpcServer.Serve(lis)
		if err != nil {
			log.Fatal(err)
		}

	}()

	http.Handle("/swagger/", httpSwagger.Handler())
	http.HandleFunc("/load-movies", h.load_movies)
	http.HandleFunc("/last-movie", h.last_movie)
	
	
	log.Fatal(http.ListenAndServe(http_addr, nil))
}


// @Summary Загрузить список фильмов
// @Produce json
// @Param from query int true "Начальный ID фильма"
// @Param to query int true "Конечный ID фильма"
// @Success 200 {object} client.LoadMoviesResponse
// @Failure 400 {string} string "Некорректные параметры"
// @Failure 502 {string} string "Сервер недоступен"
// @Router /load-movies [get]
func (h *MovieHandler) load_movies (w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Недействительная запись", http.StatusMethodNotAllowed)
		return 

	}
	
	from, err := strconv.Atoi(r.URL.Query().Get("from"))
	if err != nil {
		http.Error(w, "Недействительная запись", http.StatusBadRequest)
		return 
	}
	
	to, err := strconv.Atoi(r.URL.Query().Get("to"))
	if err != nil {
		http.Error(w, "Недействительная запись", http.StatusBadRequest)
		return 
	}

	if from <= 0 || from > to {
		http.Error(w, "Недействительная запись", http.StatusBadRequest)
		return;
	} 

	
	response := client.FetchMoviesRange(r.Context(), h.baseURL, from, to)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

	
}




// @Summary Загрузить последний фильм
// @Produce json
// @Success 200 {object} client.Movie
// @Failure 404 {string} string "Фильмы отсутствуют"
// @Failure 502 {string} string "Сервер недоступен"
// @Router /last-movie [get]
func (h *MovieHandler) last_movie (w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Недействительная запись", http.StatusMethodNotAllowed)
		return;
	}

	lastMovie, err := client.FindLastMovie(r.Context(), h.baseURL)

	if errors.Is(err, client.ErrorNotFound) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return;
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return;
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lastMovie)
}


type MovieHandler struct {
	baseURL string
}




