// Package goatcounter reads visitor counts from the GoatCounter API
// (https://www.goatcounter.com/help/api).
package goatcounter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/nurcahyaari/github-cms/internal/port"
)

// maxPages is how many pages Hits returns, the most the API gives in one call.
const maxPages = 100

// Client implements port.VisitorCounter.
type Client struct {
	http *http.Client
	// base is the API URL of a site code.
	base func(code string) string
}

func New() *Client {
	return &Client{
		http: &http.Client{Timeout: 20 * time.Second},
		base: func(code string) string { return "https://" + code + ".goatcounter.com/api/v0" },
	}
}

// totalResponse is GET /stats/total.
type totalResponse struct {
	Total int `json:"total"`
}

// hitsResponse is GET /stats/hits.
type hitsResponse struct {
	Hits []struct {
		Path  string `json:"path"`
		Title string `json:"title"`
		Count int    `json:"count"`
		Event bool   `json:"event"`
	} `json:"hits"`
}

func (c *Client) Total(ctx context.Context, code, key string, start, end time.Time) (int, error) {
	var res totalResponse
	err := c.get(ctx, code, key, "/stats/total", rangeQuery(start, end), &res)
	return res.Total, err
}

func (c *Client) Hits(ctx context.Context, code, key string, start, end time.Time) ([]port.PageHits, error) {
	q := rangeQuery(start, end)
	q.Set("limit", strconv.Itoa(maxPages))
	var res hitsResponse
	if err := c.get(ctx, code, key, "/stats/hits", q, &res); err != nil {
		return nil, err
	}
	hits := make([]port.PageHits, 0, len(res.Hits))
	for _, h := range res.Hits {
		if !h.Event {
			hits = append(hits, port.PageHits{Path: h.Path, Title: h.Title, Visitors: h.Count})
		}
	}
	return hits, nil
}

// rangeQuery is the date range of a stats call. The API wants whole hours.
func rangeQuery(start, end time.Time) url.Values {
	return url.Values{
		"start": {start.UTC().Truncate(time.Hour).Format(time.RFC3339)},
		"end":   {end.UTC().Truncate(time.Hour).Format(time.RFC3339)},
	}
}

func (c *Client) get(ctx context.Context, code, key, path string, q url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base(code)+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("goatcounter: %w", err)
	}
	defer res.Body.Close()

	switch {
	case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden:
		// Not port.ErrUnauthenticated: that one signs you out of the admin.
		return fmt.Errorf("%w: GoatCounter didn't accept the API key. Make a new one that can read statistics", port.ErrInvalid)
	case res.StatusCode == http.StatusNotFound:
		return fmt.Errorf("%w: there is no GoatCounter site %s.goatcounter.com", port.ErrInvalid, code)
	case res.StatusCode == http.StatusTooManyRequests:
		return errors.New("GoatCounter is busy. Try again in a few seconds")
	case res.StatusCode >= 300:
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return fmt.Errorf("goatcounter: GET %s: %d %s", path, res.StatusCode, msg)
	}
	return json.NewDecoder(res.Body).Decode(out)
}
