package main

import (
	"go-courses/adapter"
	grpcHandler "go-courses/handler/grpc"
	httpHandler "go-courses/handler/http"
	moviepb "go-courses/proto"
	"go-courses/usecase"
	"log"
	"net"
	"net/http"
	"os"

	_ "go-courses/docs"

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

	c := adapter.New(movie_base_url)
	us := usecase.New(c)

	httpH := httpHandler.NewMovieHandler(us)
	grpcH := grpcHandler.NewMovieHandler(us)

	lis, err := net.Listen("tcp", grpc_addr)

	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	moviepb.RegisterMovieServiceServer(grpcServer, grpcH)

	go func() {
		err := grpcServer.Serve(lis)
		if err != nil {
			log.Fatal(err)
		}

	}()

	log.Fatal(http.ListenAndServe(http_addr, httpH))
}
