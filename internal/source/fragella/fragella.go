// Package fragella reads the Fragella API. It follows their documentation, see docs/datenquellen.md.
package fragella

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"perfumelog/internal/perfume"
	"perfumelog/internal/source"
	"strconv"
	"sync"
	"time"
)

const (
	defaultBaseURL   = "https://api.fragella.com/api/v1"
	defaultImageHost = "cdn.fragella.com"

	// The search already holds all data, so details come from memory and cost no request.
	draftLifetime = 10 * time.Minute
	usageLifetime = 10 * time.Minute

	MaxImageBytes = 5 << 20

	// One search costs one of 20 requests a month, so there is no second part.
	searchLimit = 10
)

// Options replaces the fixed addresses in tests.
type Options struct {
	BaseURL        string
	ImageHost      string
	ImageTransport http.RoundTripper
}

type Client struct {
	apiKey    string
	baseURL   string
	imageHost string
	http      *http.Client
	images    *http.Client

	mu     sync.Mutex
	drafts map[string]rememberedDraft
	usage  rememberedUsage
}

type rememberedDraft struct {
	draft   perfume.Draft
	expires time.Time
}

type rememberedUsage struct {
	remaining int
	expires   time.Time
}

func New(apiKey string, options Options) *Client {
	images := source.NewHTTPClient()
	images.Transport = options.ImageTransport
	client := &Client{
		apiKey:    apiKey,
		baseURL:   defaultBaseURL,
		imageHost: defaultImageHost,
		http:      source.NewHTTPClient(),
		images:    images,
		drafts:    map[string]rememberedDraft{},
	}
	if options.BaseURL != "" {
		client.baseURL = options.BaseURL
	}
	if options.ImageHost != "" {
		client.imageHost = options.ImageHost
	}
	return client
}

func (c *Client) Search(ctx context.Context, query string) (source.Results, error) {
	address := c.baseURL + "/fragrances?" + url.Values{"search": {query}, "limit": {strconv.Itoa(searchLimit)}}.Encode()
	var hits []fragrance
	if err := c.get(ctx, address, &hits); err != nil {
		if errors.Is(err, source.ErrQuota) {
			c.clearUsage()
		}
		return source.Results{}, fmt.Errorf("search fragella: %w", err)
	}
	c.countSearch()

	var results source.Results
	if len(hits) >= searchLimit {
		results.Rest = source.RestPossible
	}
	for _, hit := range hits {
		draft := hit.draft()
		reference := source.Text(hit.ID)
		if reference == "" {
			reference = draft.Brand + "/" + draft.Name
		}
		c.remember(reference, draft)
		results.Hits = append(results.Hits, source.Candidate{
			Source:        perfume.SourceFragella,
			Reference:     reference,
			Name:          draft.Name,
			Brand:         draft.Brand,
			ReleaseYear:   draft.ReleaseYear,
			Concentration: draft.Concentration,
		})
	}
	return results, nil
}

func (c *Client) Details(_ context.Context, reference string) (perfume.Draft, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	remembered, found := c.drafts[reference]
	if !found || time.Now().After(remembered.expires) {
		return perfume.Draft{}, source.ErrNoDetails
	}
	return remembered.draft, nil
}

func (c *Client) remember(reference string, draft perfume.Draft) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for key, remembered := range c.drafts {
		if now.After(remembered.expires) {
			delete(c.drafts, key)
		}
	}
	c.drafts[reference] = rememberedDraft{draft: draft, expires: now.Add(draftLifetime)}
}

// Remaining is the number of searches left this month. Asking costs none.
func (c *Client) Remaining(ctx context.Context) (int, error) {
	if remaining, ok := c.rememberedRemaining(); ok {
		return remaining, nil
	}

	var answer struct {
		Usage struct {
			Remaining *int `json:"requests_remaining"`
		} `json:"usage"`
	}
	if err := c.get(ctx, c.baseURL+"/usage", &answer); err != nil {
		return 0, fmt.Errorf("fragella usage: %w", err)
	}
	if answer.Usage.Remaining == nil {
		return 0, fmt.Errorf("%w: usage without remaining requests", source.ErrUnavailable)
	}
	c.rememberRemaining(*answer.Usage.Remaining)
	return *answer.Usage.Remaining, nil
}

func (c *Client) rememberedRemaining() (int, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if time.Now().Before(c.usage.expires) {
		return c.usage.remaining, true
	}
	return 0, false
}

func (c *Client) rememberRemaining(remaining int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.usage = rememberedUsage{remaining: remaining, expires: time.Now().Add(usageLifetime)}
}

// countSearch spares the result page a second request. Only successful searches are billed.
// shortcut: another user of the same key shows up only after usageLifetime, ask again if that matters.
func (c *Client) countSearch() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.usage.remaining > 0 {
		c.usage.remaining--
	}
}

func (c *Client) clearUsage() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.usage = rememberedUsage{}
}

func (c *Client) get(ctx context.Context, address string, target any) error {
	header := http.Header{}
	header.Set("x-api-key", c.apiKey)

	err := source.GetJSON(ctx, c.http, address, header, target)
	var status *source.StatusError
	if !errors.As(err, &status) {
		return err
	}
	if status.Code == http.StatusTooManyRequests || status.Code == http.StatusPaymentRequired {
		return fmt.Errorf("%w: status %s", source.ErrQuota, strconv.Itoa(status.Code))
	}
	return err
}

// AllowsImage reports whether address is a picture on the Fragella image host.
func (c *Client) AllowsImage(address string) bool {
	parsed, err := url.Parse(address)
	if err != nil {
		return false
	}
	return parsed.Scheme == "https" && parsed.Host == c.imageHost && parsed.User == nil
}

func (c *Client) DownloadImage(ctx context.Context, address string) ([]byte, error) {
	if !c.AllowsImage(address) {
		return nil, errors.New("download image: address not allowed")
	}
	data, err := source.GetBytes(ctx, c.images, address, nil, MaxImageBytes)
	if err != nil {
		return nil, fmt.Errorf("download image: %w", err)
	}
	return data, nil
}
