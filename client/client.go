package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"time"
)

var ErrorNotFound = errors.New("Страница с фильмом не обнаружена")


func FetchMovie (ctx context.Context, baseURL string, id int) (Movie, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	url := fmt.Sprintf("%s/%d/info.0.json", baseURL, id)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)

	if err != nil {
		return Movie{}, err;
	}
	
	res, err := http.DefaultClient.Do(req)
	
	if err != nil {
		return Movie{}, err;
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return Movie{}, ErrorNotFound;
	}

	if res.StatusCode != http.StatusOK {
		return Movie{}, fmt.Errorf("%s", res.Status);
	}

	var movie Movie

	err = json.NewDecoder(res.Body).Decode(&movie)

	if err != nil {
		return Movie{}, err;
	}

	return movie, nil;
}

func FetchMoviesRange (ctx context.Context, baseURL string, from int, to int) LoadMoviesResponse {
	var response LoadMoviesResponse = LoadMoviesResponse{Movies: []Movie{}}
	for j := from; j <= to; j++ {

		movie, err := FetchMovie(ctx, baseURL, j)
		if err != nil {
			response.Errors = append(response.Errors, MovieError{ID: j, Error: err.Error()})
		} else {
			response.Movies = append(response.Movies, movie)
		}
	}

	return response
}

func FindLastMovie (ctx context.Context, baseURL string ) (Movie, error) {
	firstIndexMovie := 1

	lastMovie, err  := FetchMovie(ctx, baseURL, firstIndexMovie)

	if errors.Is(err, ErrorNotFound) {
		return Movie{}, err;
	}
	
	if err != nil {
		return Movie{}, err;
	}

	low := firstIndexMovie
	high := 2

	for {
		movie, err := FetchMovie(ctx, baseURL, high) 

		if errors.Is(err, ErrorNotFound) {
			break;
		}

		if err != nil {
			return Movie{}, err;
		}

		lastMovie = movie
		low = high
		high *= 2
	}

	for low + 1 < high {
		mid := int(math.Ceil(float64(low + (high - low) / 2)))
		movie, err := FetchMovie(ctx, baseURL, mid)

		if errors.Is(err, ErrorNotFound){
			high = mid
			continue;
		}

		if err == nil {
			lastMovie = movie
			low = mid
		} else {
			return Movie{}, err;
		}
	}

	return lastMovie, nil

}


type Movie struct {
	Id int `json:"id"`
	Title string `json:"title"`
	Year int `json:"year"`
	Director string `json:"director"`
}

type MovieError struct {
	ID int `json: "id"`
	Error string `json: "error"`
}

type LoadMoviesResponse struct {
	Movies []Movie `json: "movies"`
	Errors []MovieError `json: "errors"`
}
