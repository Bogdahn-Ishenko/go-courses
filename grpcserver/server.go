package grpcserver

import (
	"context"
	"errors"
	"go-curses/task3/client"
	moviepb "go-curses/task3/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	moviepb.UnimplementedMovieServiceServer
	BaseURL string
}

	// LoadMovies(context.Context, *LoadMoviesRequest) (*LoadMoviesResponse, error)
	// GetLastMovie(context.Context, *GetLastMovieRequest) (*Movie, error)

func (s *Server) LoadMovies (ctx context.Context, r *moviepb.LoadMoviesRequest) (*moviepb.LoadMoviesResponse, error) {
	if r.From <= 0 || r.To < r.From {
		return nil, status.Error(codes.InvalidArgument, "Невалидные аргументы")
	}

	res := client.FetchMoviesRange(ctx, s.BaseURL, int(r.From), int(r.To))

	resp := &moviepb.LoadMoviesResponse{}

	for _, e := range res.Errors {
		respE := &moviepb.MovieError{Id: int32(e.ID), Error: e.Error}
		resp.Errors = append(resp.Errors, respE)
	}

	for _, m := range res.Movies {
		respM := &moviepb.Movie{Id: int32(m.Id), Title: m.Title, Year: int32(m.Year), Director: m.Director}
		resp.Movies = append(resp.Movies, respM)
	}

	return resp, nil
}
func (s *Server) GetLastMovie (ctx context.Context, r *moviepb.GetLastMovieRequest) (*moviepb.Movie, error) {
	res, err := client.FindLastMovie(ctx, s.BaseURL)
	if errors.Is(err, client.ErrorNotFound) {
		return nil, status.Error(codes.NotFound, "Фильмы отсутствуют")
	}

	if err != nil {
		return nil, status.Error(codes.Unavailable, err.Error())
	}

	resp := &moviepb.Movie{
		Id: int32(res.Id),
		Title: res.Title,
		Year: int32(res.Year),
		Director: res.Director,
	}


	return resp, nil

}