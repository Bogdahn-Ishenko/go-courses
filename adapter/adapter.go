package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"go-courses/domain"
	"net/http"
	"time"
)

type responseMovie struct {
	Id       int    `json:"id"`
	Title    string `json:"title"`
	Year     int    `json:"year"`
	Director string `json:"director"`
}

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func New(baseURL string) *Client {
	return &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 60 * time.Second},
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

	var dto responseMovie
	err = json.NewDecoder(res.Body).Decode(&dto)

	if err != nil {
		return domain.Movie{}, err
	}

	return domain.Movie{
		Id:       dto.Id,
		Title:    dto.Title,
		Year:     dto.Year,
		Director: dto.Director,
	}, nil
}
