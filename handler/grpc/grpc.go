package grpc

import (
	"context"
	"errors"
	"go-courses/domain"
	moviepb "go-courses/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type MovieUsecase interface {
	LoadMovies(ctx context.Context, from int, to int) (domain.LoadMoviesResponse, error)
	LastMovie(ctx context.Context) (domain.Movie, error)
}

type MovieHandler struct {
	moviepb.UnimplementedMovieServiceServer
	us MovieUsecase
}

func NewMovieHandler(us MovieUsecase) *MovieHandler {

	h := &MovieHandler{us: us}
	return h
}

func (h *MovieHandler) LoadMovies(ctx context.Context, r *moviepb.LoadMoviesRequest) (*moviepb.LoadMoviesResponse, error) {

	res, err := h.us.LoadMovies(ctx, int(r.From), int(r.To))

	if err != nil {
		if errors.Is(err, domain.ErrorInvalidRange) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, status.Error(codes.Unavailable, err.Error())
	}

	resp := &moviepb.LoadMoviesResponse{}

	for _, e := range res.Errors {
		respE := &moviepb.MovieError{
			Id:    int32(e.ID),
			Error: e.Error,
		}
		resp.Errors = append(resp.Errors, respE)
	}

	for _, m := range res.Movies {
		respM := &moviepb.Movie{
			Id:       int32(m.Id),
			Title:    m.Title,
			Year:     int32(m.Year),
			Director: m.Director,
		}
		resp.Movies = append(resp.Movies, respM)
	}

	return resp, nil
}

func (h *MovieHandler) GetLastMovie(ctx context.Context, r *moviepb.GetLastMovieRequest) (*moviepb.Movie, error) {
	res, err := h.us.LastMovie(ctx)

	if err != nil {
		if errors.Is(err, domain.ErrorMoviesNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Error(codes.Unavailable, err.Error())
	}

	resp := &moviepb.Movie{
		Id:       int32(res.Id),
		Title:    res.Title,
		Year:     int32(res.Year),
		Director: res.Director,
	}

	return resp, nil
}
