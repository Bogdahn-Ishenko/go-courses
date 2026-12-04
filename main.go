package main

import (
	"go-curses/task4/client"
	"go-curses/task4/handler"
	moviepb "go-curses/task4/proto"
	"go-curses/task4/usecase"
	"log"
	"net"
	"net/http"
	"os"

	_ "go-curses/task4/docs"

	"google.golang.org/grpc"
)

// @title Movies API
// @version 1.0
// @description API для получения фильмов.
// @BasePath /
// @host localhost:8080
func main() {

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

	// h := &MovieHandler{baseURL: movie_base_url}
	// s := &grpcserver.Server{BaseURL: movie_base_url}
	// movie_base_url := os.Getenv("MOVIE_BASE_URL")

	c := client.New(movie_base_url)
	us := usecase.New(c)

	handler.NewMovieHandler(us)

	lis, err := net.Listen("tcp", grpc_addr)

	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	moviepb.RegisterMovieServiceServer(grpcServer, s)

	go func() {
		err := grpcServer.Serve(lis)
		if err != nil {
			log.Fatal(err)
		}

	}()

	// http.Handle("/swagger/", httpSwagger.Handler())
	// http.HandleFunc("/load-movies", h.load_movies)
	// http.HandleFunc("/last-movie", h.last_movie)

	httpHandler := handler.NewMovieHandler(movie_base_url)

	log.Fatal(http.ListenAndServe(http_addr, httpHandler))
}
