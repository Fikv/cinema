package restyclient

import (
	"context"
	"strconv"

	"github.com/go-resty/resty/v2"
)

type Movie struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Year  int    `json:"year"`
}

type Character struct {
	ID      int64  `json:"id"`
	MovieID int64  `json:"movie_id"`
	Name    string `json:"name"`
}

type ErrorResp struct {
	Error string `json:"error"`
}

type Client struct{ http *resty.Client }

func New(baseURL string) *Client {
	return &Client{http: resty.New().SetBaseURL(baseURL)}
}

func (c *Client) ListMovies(ctx context.Context) ([]Movie, *ErrorResp, error) {
	var out []Movie
	var er ErrorResp
	resp, err := c.http.R().
		SetContext(ctx).
		SetResult(&out).
		SetError(&er).
		Get("/movies")
	if err != nil {
		return nil, nil, err
	}
	if resp.IsError() {
		return nil, &er, nil
	}
	return out, nil, nil
}
