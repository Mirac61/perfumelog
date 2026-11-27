// Package scento reads the free Scento perfume API, see docs/datenquellen.md.
package scento

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"perfumelog/internal/perfume"
	"perfumelog/internal/source"
	"regexp"
	"slices"
	"strings"
	"time"
)

const BaseURL = "https://www.scento.com/api/perfume/v1"

const (
	maxParts              = 5
	maxContinuationLength = 200
	// The server cuts off an answer after 30 seconds, and Fragella may have used 10 of them.
	searchTimeout = 15 * time.Second
)

var slugPattern = regexp.MustCompile(`^[a-z0-9-]+$`)

type Client struct {
	baseURL string
	http    *http.Client
}

func New(baseURL string) *Client {
	return &Client{baseURL: baseURL, http: source.NewHTTPClient()}
}

type searchAnswer struct {
	Continuation string `json:"continuation"`
	Detail       struct {
		Matches []struct {
			Name   string `json:"name"`
			House  string `json:"house"`
			Family string `json:"family"`
			Page   string `json:"page"`
		} `json:"matches"`
	} `json:"detail"`
}

func (c *Client) Search(ctx context.Context, query string) (source.Results, error) {
	ctx, cancel := context.WithTimeout(ctx, searchTimeout)
	defer cancel()

	var results source.Results
	parameters := url.Values{"q": {query}, "kind": {"perfume"}}
	for part := 1; part <= maxParts; part++ {
		hits, continuation, err := c.searchPart(ctx, parameters)
		if err != nil {
			if part == 1 {
				return source.Results{}, fmt.Errorf("search scento: %w", err)
			}
			slog.Warn("scento search stopped early", "part", part, "error", err)
			results.Rest = source.RestFailed
			return results, nil
		}

		results.Hits = append(results.Hits, hits...)
		if continuation == "" {
			return results, nil
		}
		if len(continuation) > maxContinuationLength {
			slog.Warn("scento continuation too long", "length", len(continuation))
			results.Rest = source.RestFailed
			return results, nil
		}
		parameters.Set("continuation", continuation)
	}

	results.Rest = source.RestBeyondLimit
	return results, nil
}

func (c *Client) searchPart(ctx context.Context, parameters url.Values) ([]source.Candidate, string, error) {
	var answer searchAnswer
	if err := source.GetJSON(ctx, c.http, c.baseURL+"/search?"+parameters.Encode(), nil, &answer); err != nil {
		return nil, "", err
	}

	var candidates []source.Candidate
	for _, match := range answer.Detail.Matches {
		candidates = append(candidates, source.Candidate{
			Source:    perfume.SourceScento,
			Reference: slugOf(match.Page),
			Name:      source.Text(match.Name),
			Brand:     source.Text(match.House),
			Family:    source.Text(match.Family),
		})
	}
	return candidates, answer.Continuation, nil
}

// slugOf reads the slug from a perfume page. Other pages, for example a brand, have no details.
func slugOf(page string) string {
	parsed, err := url.Parse(page)
	if err != nil {
		return ""
	}
	slug, isPerfumePage := strings.CutPrefix(parsed.Path, "/perfumes/")
	if !isPerfumePage || !slugPattern.MatchString(slug) {
		return ""
	}
	return slug
}

type detailAnswer struct {
	Detail struct {
		Name          string `json:"name"`
		House         string `json:"house"`
		Year          int    `json:"year"`
		Concentration string `json:"concentration"`
		Family        string `json:"family"`
		Pyramid       struct {
			Top   []string `json:"top"`
			Heart []string `json:"heart"`
			Base  []string `json:"base"`
		} `json:"pyramid"`
		Notes          []string `json:"notes"`
		CharacterWords []string `json:"character_words"`
		Wears          struct {
			Seasons []string `json:"seasons"`
			Hours   []string `json:"hours"`
		} `json:"wears"`
	} `json:"detail"`
}

func (c *Client) Details(ctx context.Context, reference string) (perfume.Draft, error) {
	if !slugPattern.MatchString(reference) {
		return perfume.Draft{}, source.ErrNoDetails
	}

	var answer detailAnswer
	err := source.GetJSON(ctx, c.http, c.baseURL+"/perfumes/"+reference, nil, &answer)
	var status *source.StatusError
	if errors.As(err, &status) && status.Code == http.StatusNotFound {
		return perfume.Draft{}, source.ErrNoDetails
	}
	if err != nil {
		return perfume.Draft{}, fmt.Errorf("scento details: %w", err)
	}

	detail := answer.Detail
	notes := slices.Concat(
		source.Notes(perfume.LayerTop, detail.Pyramid.Top),
		source.Notes(perfume.LayerHeart, detail.Pyramid.Heart),
		source.Notes(perfume.LayerBase, detail.Pyramid.Base),
	)
	if len(notes) == 0 {
		notes = source.Notes(perfume.LayerUnsorted, detail.Notes)
	}

	// The family looked odd in tests, so it only counts when the words say nothing.
	directions := source.Directions(detail.CharacterWords)
	if len(directions) == 0 {
		directions = source.Directions(strings.Fields(detail.Family))
	}

	return perfume.Draft{
		Name:          source.Text(detail.Name),
		Brand:         source.Text(detail.House),
		Concentration: source.Concentration(detail.Concentration),
		ReleaseYear:   source.Year(detail.Year),
		Notes:         notes,
		Directions:    directions,
		Seasons:       known(detail.Wears.Seasons, perfume.Seasons()),
		Daytimes:      known(detail.Wears.Hours, perfume.Daytimes()),
	}, nil
}

func known[T ~string](values []string, allowed []T) []T {
	var result []T
	for _, value := range values {
		if parsed, ok := perfume.ParseValue(value, allowed); ok {
			result = append(result, parsed)
		}
	}
	return result
}
