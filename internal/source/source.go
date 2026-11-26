// Package source holds what the perfume data sources share.
package source

import (
	"context"
	"errors"
	"perfumelog/internal/perfume"
)

var (
	ErrNoDetails   = errors.New("source: no details for this perfume")
	ErrQuota       = errors.New("source: monthly quota used up")
	ErrUnavailable = errors.New("source: not reachable")
)

// Candidate is one search hit. An empty Reference means there are no details to fetch.
type Candidate struct {
	Source        perfume.Source
	Reference     string
	Name          string
	Brand         string
	ReleaseYear   int
	Concentration perfume.Concentration
}

type Source interface {
	Search(ctx context.Context, query string) ([]Candidate, error)
	Details(ctx context.Context, reference string) (perfume.Draft, error)
}
