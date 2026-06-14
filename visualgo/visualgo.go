// Package visualgo is the library behind the visualgo CLI.
package visualgo

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// Config holds all tunables for a Client.
type Config struct {
	BaseURL   string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
	UserAgent string
}

// DefaultConfig returns production-ready defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://visualgo.net",
		Rate:      500 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
		UserAgent: "visualgo/dev (+https://github.com/tamnd/visualgo-cli)",
	}
}

// Client talks to visualgo.net.
type Client struct {
	cfg  Config
	http *http.Client
	last time.Time
}

// NewClient builds a Client from cfg.
func NewClient(cfg Config) *Client {
	return &Client{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout}}
}

var (
	vizItemRe = regexp.MustCompile(`(?s)<li id='([a-z0-9]+)' class="viz">(.*?)</li>`)
	titleRe   = regexp.MustCompile(`class='indv-viz-title'[^>]*>([^<]+)<`)
	filterRe  = regexp.MustCompile(`class='filter'>([^<]+)<`)
)

// List returns all algorithm visualizations from the VisualAlgo home page.
func (c *Client) List(ctx context.Context) ([]*Algorithm, error) {
	body, err := c.get(ctx, c.cfg.BaseURL+"/en")
	if err != nil {
		return nil, err
	}
	return parseAlgorithms(string(body), c.cfg.BaseURL), nil
}

func parseAlgorithms(html, baseURL string) []*Algorithm {
	items := vizItemRe.FindAllStringSubmatch(html, -1)
	out := make([]*Algorithm, 0, len(items))
	for i, m := range items {
		slug := m[1]
		inner := m[2]

		titleMatch := titleRe.FindStringSubmatch(inner)
		if titleMatch == nil {
			continue
		}
		title := strings.TrimSpace(titleMatch[1])

		tagMatches := filterRe.FindAllStringSubmatch(inner, -1)
		tags := make([]string, 0, len(tagMatches))
		for _, tm := range tagMatches {
			tags = append(tags, strings.TrimSpace(tm[1]))
		}

		out = append(out, &Algorithm{
			Rank:  i + 1,
			Slug:  slug,
			Title: title,
			Tags:  strings.Join(tags, ","),
			URL:   fmt.Sprintf("%s/en/%s", baseURL, slug),
		})
	}
	return out
}

func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, url string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}
