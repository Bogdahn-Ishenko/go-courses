package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"go-courses/adapter"
	grpcHandler "go-courses/handler/grpc"
	httpHandler "go-courses/handler/http"
	moviepb "go-courses/proto"
	"go-courses/repository"
	"go-courses/syncer"
	"go-courses/usecase"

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
	db_url := os.Getenv("DATABASE_URL")

	if http_addr == "" {
		http_addr = ":8080"
	}
	if grpc_addr == "" {
		grpc_addr = ":9090"
	}
	if movie_base_url == "" {
		movie_base_url = "https://homeworksite.site"
	}
	if db_url == "" {
		db_url = "postgres://user:password@localhost:5432/movies_db?sslmode=disable"
	}

	db, err := InitDB(db_url)
	if err != nil {
		log.Fatalf("failed to init db: %v", err)
	}
	defer db.Close()

	repo := repository.NewMovieRepository(db)
	c := adapter.New(movie_base_url)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	log.Println("Starting database sync...")
	sync := syncer.NewSyncer(c, repo)
	if err := sync.Sync(ctx); err != nil {
		log.Fatalf("sync failed: %v", err)
	}
	log.Println("Sync completed successfully!")

	us := usecase.New(repo)

	httpH := httpHandler.NewMovieHandler(us)
	grpcH := grpcHandler.NewMovieHandler(us)

	lis, err := net.Listen("tcp", grpc_addr)
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	moviepb.RegisterMovieServiceServer(grpcServer, grpcH)

	go func() {
		log.Printf("Starting gRPC server on %s", grpc_addr)
		err := grpcServer.Serve(lis)
		if err != nil {
			log.Fatal(err)
		}
	}()

	log.Printf("Starting HTTP server on %s", http_addr)
	log.Fatal(http.ListenAndServe(http_addr, httpH))
}