package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"go-courses/adapter"
	"go-courses/domain"
	grpcHandler "go-courses/handler/grpc"
	httpHandler "go-courses/handler/http"
	moviepb "go-courses/proto"
	"go-courses/repository"
	"go-courses/syncer"
	"go-courses/usecase"

	_ "go-courses/docs"

	"github.com/redis/go-redis/v9"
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
	redis_addr := os.Getenv("REDIS_ADDR")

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
	if redis_addr == "" {
		redis_addr = "localhost:6379"
	}

	db, err := InitDB(db_url)
	if err != nil {
		log.Fatalf("%s: %v", domain.ErrorInitializationBD, err)
	}
	defer db.Close()

	rdb := redis.NewClient(&redis.Options{
		Addr: redis_addr,
	})

	defer rdb.Close()

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("%s: %v", domain.ErrorRedisConnection, err)
	}

	repo := repository.NewMovieRepository(db)
	c := adapter.New(movie_base_url)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	log.Println("Запуск синхронизации базы данных...")
	sync := syncer.NewSyncer(c, repo)
	if err := sync.Sync(ctx); err != nil {
		log.Fatalf("%s: %v", domain.ErrorSynchronization, err)
	}
	log.Println("Синхронизация завершена успешно!")

	redisRepo := repository.NewRedisRepository((rdb))
	us := usecase.New(repo, redisRepo)

	log.Println("Построение поискового индекса Redis...")

	if err := us.BuildIndex(ctx); err != nil {
		log.Fatalf("%s: %v", domain.ErrorBuildRedisIndex, err)
	}

	log.Print("Поисковой индекс успешно создан!")

	httpH := httpHandler.NewMovieHandler(us)
	grpcH := grpcHandler.NewMovieHandler(us)

	lis, err := net.Listen("tcp", grpc_addr)
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	moviepb.RegisterMovieServiceServer(grpcServer, grpcH)

	go func() {
		log.Printf("Запуск сервера gRPC на %s", grpc_addr)
		err := grpcServer.Serve(lis)
		if err != nil {
			log.Fatal(err)
		}
	}()

	log.Printf("Запуск HTTP сервера на %s", http_addr)
	log.Fatal(http.ListenAndServe(http_addr, httpH))
}
