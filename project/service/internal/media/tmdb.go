package media

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"golang.org/x/time/rate"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

const (
	baseURL       = "https://api.themoviedb.org/3"
	imageBase     = "https://image.tmdb.org/t/p"
	posterSize    = "w500"
	backdropSize  = "w780"
	language      = "en-US"
	maxAttempts   = 3
	requestsPerSc = 30
)

type TMDBClient struct {
	apiKey  string
	baseURL string
	http    *http.Client
	limiter *rate.Limiter
}

func NewTMDBClient(apiKey string) *TMDBClient {
	return &TMDBClient{
		apiKey:  apiKey,
		baseURL: baseURL,
		http:    &http.Client{Timeout: 15 * time.Second},
		limiter: rate.NewLimiter(rate.Limit(requestsPerSc), requestsPerSc),
	}
}

type genreDTO struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type keywordDTO struct {
	Name string `json:"name"`
}

type detailsDTO struct {
	Id           int        `json:"id"`
	Title        string     `json:"title"`
	Name         string     `json:"name"`
	Tagline      string     `json:"tagline"`
	Overview     string     `json:"overview"`
	PosterPath   string     `json:"poster_path"`
	BackdropPath string     `json:"backdrop_path"`
	ReleaseDate  string     `json:"release_date"`
	FirstAirDate string     `json:"first_air_date"`
	VoteAverage  float64    `json:"vote_average"`
	Genres       []genreDTO `json:"genres"`
	GenreIds     []int      `json:"genre_ids"`
	Keywords     struct {
		Keywords []keywordDTO `json:"keywords"`
		Results  []keywordDTO `json:"results"`
	} `json:"keywords"`
}

func (d detailsDTO) toDomain(mt mediapg.MediaType) mediapg.Media {
	m := mediapg.Media{
		Id:          d.Id,
		MediaType:   mt,
		Title:       d.Title,
		Tagline:     d.Tagline,
		Overview:    d.Overview,
		ReleaseDate: d.ReleaseDate,
		VoteAverage: d.VoteAverage,
		Genres:      make([]mediapg.Genre, 0, len(d.Genres)),
	}
	if mt == mediapg.MediaTV {
		m.Title = d.Name
		m.ReleaseDate = d.FirstAirDate
	}
	if d.PosterPath != "" {
		m.PosterURL = imageURL(posterSize, d.PosterPath)
	}
	if d.BackdropPath != "" {
		m.BackdropURL = imageURL(backdropSize, d.BackdropPath)
	}
	for _, g := range d.Genres {
		m.Genres = append(m.Genres, mediapg.Genre{Id: g.Id, Name: g.Name})
	}
	for _, k := range append(d.Keywords.Keywords, d.Keywords.Results...) {
		m.Keywords = append(m.Keywords, k.Name)
	}
	return m
}

func imageURL(size, path string) string {
	return imageBase + "/" + size + path
}

func (c *TMDBClient) Details(ctx context.Context, ref mediapg.ItemRef) (mediapg.Media, error) {
	q := url.Values{"append_to_response": {"keywords"}}
	var dto detailsDTO
	path := fmt.Sprintf("/%s/%d", ref.MediaType, ref.TMDBId)
	if err := c.get(ctx, path, q, &dto); err != nil {
		return mediapg.Media{}, err
	}
	return dto.toDomain(ref.MediaType), nil
}

func (c *TMDBClient) List(ctx context.Context, mt mediapg.MediaType, source string, page int) ([]int, error) {
	q := url.Values{"page": {strconv.Itoa(page)}}
	var resp struct {
		Results []struct {
			Id int `json:"id"`
		} `json:"results"`
	}
	if err := c.get(ctx, fmt.Sprintf("/%s/%s", mt, source), q, &resp); err != nil {
		return nil, err
	}
	ids := make([]int, 0, len(resp.Results))
	for _, r := range resp.Results {
		ids = append(ids, r.Id)
	}
	return ids, nil
}

func (c *TMDBClient) Search(ctx context.Context, query string, page int) ([]mediapg.Media, error) {
	q := url.Values{"query": {query}, "page": {strconv.Itoa(page)}, "include_adult": {"false"}}
	var resp struct {
		Results []struct {
			detailsDTO
			MediaType string `json:"media_type"`
		} `json:"results"`
	}
	if err := c.get(ctx, "/search/multi", q, &resp); err != nil {
		return nil, err
	}
	out := make([]mediapg.Media, 0, len(resp.Results))
	for _, r := range resp.Results {
		mt, err := mediapg.ParseMediaType(r.MediaType)
		if err != nil {
			continue
		}
		m := r.detailsDTO.toDomain(mt)
		out = append(out, m)
	}
	return out, nil
}

func (c *TMDBClient) get(ctx context.Context, path string, q url.Values, dst any) error {
	if q == nil {
		q = url.Values{}
	}
	q.Set("api_key", c.apiKey)
	q.Set("language", language)
	endpoint := c.baseURL + path + "?" + q.Encode()

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err := c.limiter.Wait(ctx); err != nil {
			return err
		}
		retryAfter, err := c.do(ctx, endpoint, dst)
		if err == nil || !stderrors.Is(err, errRetryable) {
			return err
		}
		lastErr = err
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(retryAfter):
		}
	}
	return lastErr
}

var errRetryable = stderrors.New("retryable tmdb response")

func (c *TMDBClient) do(ctx context.Context, endpoint string, dst any) (time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		return time.Second, fmt.Errorf("%w: %v", errRetryable, redactKey(err))
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotFound:
		io.Copy(io.Discard, resp.Body)
		return 0, errors.NotFound
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
		io.Copy(io.Discard, resp.Body)
		wait := time.Second
		if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && s > 0 {
			wait = time.Duration(s) * time.Second
		}
		return wait, fmt.Errorf("%w: status %d", errRetryable, resp.StatusCode)
	case resp.StatusCode != http.StatusOK:
		io.Copy(io.Discard, resp.Body)
		return 0, fmt.Errorf("tmdb: unexpected status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return 0, fmt.Errorf("tmdb: decode response: %w", err)
	}
	return 0, nil
}

func redactKey(err error) error {
	var urlErr *url.Error
	if stderrors.As(err, &urlErr) {
		return fmt.Errorf("%s request failed: %w", urlErr.Op, urlErr.Err)
	}
	return err
}
