package grpc_test

import (
	"context"
	"errors"
	"net"
	"testing"

	"go-courses/domain"
	grpcHandler "go-courses/handler/grpc"
	moviepb "go-courses/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type stubGRPCUsecase struct {
	loadResp  domain.LoadMoviesResponse
	loadErr   error
	lastMovie domain.Movie
	lastErr   error
}

func (s *stubGRPCUsecase) LoadMovies(ctx context.Context, from int, to int) (domain.LoadMoviesResponse, error) {
	return s.loadResp, s.loadErr
}

func (s *stubGRPCUsecase) LastMovie(ctx context.Context) (domain.Movie, error) {
	return s.lastMovie, s.lastErr
}

func TestGRPCHandler(t *testing.T) {
	lis := bufconn.Listen(1024 * 1024)
	uc := &stubGRPCUsecase{
		loadResp: domain.LoadMoviesResponse{
			Movies: []domain.Movie{{Id: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky"}},
			Errors: []domain.MovieError{{ID: 2, Error: domain.ErrorMoviesNotFound.Error()}},
		},
		lastMovie: domain.Movie{Id: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky"},
	}

	srv := grpc.NewServer()
	moviepb.RegisterMovieServiceServer(srv, grpcHandler.NewMovieHandler(uc))
	go func() {
		_ = srv.Serve(lis)
	}()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, s string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("Ошибка подключения к gRPC серверу: %v", err)
	}
	t.Cleanup(func() {
		_ = conn.Close()
	})

	client := moviepb.NewMovieServiceClient(conn)
	ctx := context.Background()

	loadRes, err := client.LoadMovies(ctx, &moviepb.LoadMoviesRequest{From: 1, To: 2})
	if err != nil || len(loadRes.Movies) != 1 || len(loadRes.Errors) != 1 {
		t.Fatalf("LoadMovies неожиданный результат: %+v, ошибка: %v", loadRes, err)
	}

	uc.loadErr = domain.ErrorInvalidRange
	_, err = client.LoadMovies(ctx, &moviepb.LoadMoviesRequest{From: 5, To: 1})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("Ожидался статус InvalidArgument, получено: %v", status.Code(err))
	}

	uc.loadErr = errors.New("Ошибка базы данных")
	_, err = client.LoadMovies(ctx, &moviepb.LoadMoviesRequest{From: 1, To: 2})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("Ожидался статус Unavailable, получено: %v", status.Code(err))
	}

	lastRes, err := client.GetLastMovie(ctx, &moviepb.GetLastMovieRequest{})
	if err != nil || lastRes.Title != "Solaris" {
		t.Fatalf("GetLastMovie неожиданный результат: %+v, ошибка: %v", lastRes, err)
	}

	uc.lastErr = domain.ErrorMoviesNotFound
	_, err = client.GetLastMovie(ctx, &moviepb.GetLastMovieRequest{})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("Ожидался статус NotFound, получено: %v", status.Code(err))
	}
}
