package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go-curses/task4/domain"
	"math"
	"net/http"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func New(baseURL string) *Client {
	return &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *Client) FetchMovie(ctx context.Context, id int) (domain.Movie, error) {
	url := fmt.Sprintf("%s/%d/info.0.json", c.baseURL, id)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)

	if err != nil {
		return domain.Movie{}, err
	}

	res, err := c.httpClient.Do(req)

	if err != nil {
		return domain.Movie{}, err
	}

	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return domain.Movie{}, domain.ErrorMoviesNotFound
	}

	if res.StatusCode != http.StatusOK {
		return domain.Movie{}, fmt.Errorf("%s", res.Status)
	}

	var movie domain.Movie
	err = json.NewDecoder(res.Body).Decode(&movie)

	if err != nil {
		return domain.Movie{}, err
	}

	return movie, nil
}

func (c *Client) FetchMoviesRange(ctx context.Context, from int, to int) domain.LoadMoviesResponse {
	var response domain.LoadMoviesResponse = domain.LoadMoviesResponse{Movies: []domain.Movie{}}

	for j := from; j <= to; j++ {
		movie, err := c.FetchMovie(ctx, j)

		if err != nil {
			response.Errors = append(response.Errors, domain.MovieError{ID: j, Error: err.Error()})
		} else {
			response.Movies = append(response.Movies, movie)
		}
	}

	return response
}

func (c *Client) FindLastMovie(ctx context.Context) (domain.Movie, error) {
	firstIndexMovie := 1

	lastMovie, err := c.FetchMovie(ctx, firstIndexMovie)

	if errors.Is(err, domain.ErrorMoviesNotFound) {
		return domain.Movie{}, err
	}

	if err != nil {
		return domain.Movie{}, err
	}

	low := firstIndexMovie
	high := 2

	for {
		movie, err := c.FetchMovie(ctx, high)

		if errors.Is(err, domain.ErrorMoviesNotFound) {
			break
		}

		if err != nil {
			return domain.Movie{}, err
		}

		lastMovie = movie
		low = high
		high *= 2
	}

	for low+1 < high {
		mid := int(math.Ceil(float64(low + (high-low)/2)))
		movie, err := c.FetchMovie(ctx, mid)

		if errors.Is(err, domain.ErrorMoviesNotFound) {
			high = mid
			continue
		}

		if err == nil {
			lastMovie = movie
			low = mid
		} else {
			return domain.Movie{}, err
		}
	}

	return lastMovie, nil

}
