package moviepb_test

import (
	"testing"

	pb "go-courses/proto"

	"google.golang.org/protobuf/proto"
)

func TestProtoGenerated(t *testing.T) {
	req := &pb.LoadMoviesRequest{From: 1, To: 5}
	if req.GetFrom() != 1 || req.GetTo() != 5 {
		t.Fatalf("Неверные поля LoadMoviesRequest: %v", req)
	}
	_ = req.String()
	req.ProtoMessage()
	_, _ = req.Descriptor()
	req.Reset()

	movie := &pb.Movie{
		Id:       1,
		Title:    "Solaris",
		Year:     1972,
		Director: "Andrei Tarkovsky",
	}
	if movie.GetId() != 1 || movie.GetTitle() != "Solaris" || movie.GetYear() != 1972 || movie.GetDirector() != "Andrei Tarkovsky" {
		t.Fatalf("Неверные поля Movie: %v", movie)
	}
	_ = movie.String()
	movie.ProtoMessage()
	_, _ = movie.Descriptor()

	movErr := &pb.MovieError{Id: 2, Error: "Ошибка"}
	if movErr.GetId() != 2 || movErr.GetError() != "Ошибка" {
		t.Fatalf("Неверные поля MovieError: %v", movErr)
	}
	_ = movErr.String()
	movErr.ProtoMessage()
	_, _ = movErr.Descriptor()

	resp := &pb.LoadMoviesResponse{
		Movies: []*pb.Movie{movie},
		Errors: []*pb.MovieError{movErr},
	}
	if len(resp.GetMovies()) != 1 || len(resp.GetErrors()) != 1 {
		t.Fatalf("Неверные поля LoadMoviesResponse: %v", resp)
	}
	_ = resp.String()
	resp.ProtoMessage()
	_, _ = resp.Descriptor()

	raw, err := proto.Marshal(resp)
	if err != nil {
		t.Fatalf("Ошибка Marshal: %v", err)
	}
	var decoded pb.LoadMoviesResponse
	if err := proto.Unmarshal(raw, &decoded); err != nil || len(decoded.GetMovies()) != 1 {
		t.Fatalf("Ошибка Unmarshal: %v, len=%d", err, len(decoded.GetMovies()))
	}

	movie.Reset()
	movErr.Reset()
	resp.Reset()

	lastReq := &pb.GetLastMovieRequest{}
	_ = lastReq.String()
	lastReq.ProtoMessage()
	_, _ = lastReq.Descriptor()
	lastReq.Reset()

	var unimpl pb.UnimplementedMovieServiceServer
	if _, err := unimpl.LoadMovies(t.Context(), req); err == nil {
		t.Fatal("Ожидалась ошибка Unimplemented для LoadMovies")
	}
	if _, err := unimpl.GetLastMovie(t.Context(), lastReq); err == nil {
		t.Fatal("Ожидалась ошибка Unimplemented для GetLastMovie")
	}

	msg := req.ProtoReflect().Descriptor()
	_ = msg.FullName()
	_ = req.ProtoReflect().New()
	_ = req.ProtoReflect().Type()
}