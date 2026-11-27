package web

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"perfumelog/internal/perfume"
	"perfumelog/internal/source"
	"perfumelog/internal/source/fragella"
	"perfumelog/ui/pages"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Hits stay in memory this long, so choosing one or repeating a search costs no request.
const hitLifetime = 10 * time.Minute

const (
	noticeQuota        = "Das Fragella-Kontingent ist leer. Die Treffer kommen von Scento."
	noticeFragellaDown = "Fragella ist gerade nicht erreichbar. Die Treffer kommen von Scento."
)

type lookup struct {
	fragella *fragella.Client // nil without an API key
	scento   source.Source

	mu     sync.Mutex
	recent []search
	lastID int
}

type search struct {
	id      int
	userID  int64
	origin  perfume.Source
	query   string
	hits    []source.Candidate
	rest    source.Rest
	expires time.Time
}

func newLookup(fragellaClient *fragella.Client, scentoClient source.Source) *lookup {
	return &lookup{fragella: fragellaClient, scento: scentoClient}
}

// find asks Fragella first and falls back to Scento.
func (l *lookup) find(ctx context.Context, userID int64, query string, wantScento bool) (search, pages.Fallback, error) {
	if l.fragella == nil || wantScento {
		found, err := l.ask(ctx, userID, query, perfume.SourceScento, l.scento)
		return found, pages.FallbackNone, err
	}

	found, err := l.ask(ctx, userID, query, perfume.SourceFragella, l.fragella)
	if err == nil {
		return found, pages.FallbackNone, nil
	}
	slog.Warn("fragella search failed", "error", err)

	fallback := pages.FallbackDown
	if errors.Is(err, source.ErrQuota) {
		fallback = pages.FallbackQuota
	}
	found, err = l.ask(ctx, userID, query, perfume.SourceScento, l.scento)
	return found, fallback, err
}

func (l *lookup) ask(ctx context.Context, userID int64, query string, origin perfume.Source, from source.Source) (search, error) {
	key := strings.ToLower(query)
	if earlier, found := l.earlier(func(old search) bool {
		sameSearch := old.userID == userID && old.origin == origin && old.query == key
		// An incomplete list is not reused, so searching again really asks again.
		return sameSearch && old.rest != source.RestFailed
	}); found {
		return earlier, nil
	}

	started := time.Now()
	results, err := from.Search(ctx, query)
	// The query stays out of the log. A failure is reported by the caller.
	slog.Info("source searched", "source", origin, "duration", time.Since(started).Round(time.Millisecond), "hits", len(results.Hits), "failed", err != nil)
	if err != nil {
		return search{origin: origin}, fmt.Errorf("lookup: %w", err)
	}
	return l.keep(search{userID: userID, origin: origin, query: key, hits: results.Hits, rest: results.Rest}), nil
}

// kept returns the search behind a result page. The query must match, because numbers start over after a restart.
func (l *lookup) kept(userID int64, searchID int, query string) (search, bool) {
	key := strings.ToLower(query)
	return l.earlier(func(s search) bool {
		return s.id == searchID && s.userID == userID && s.query == key
	})
}

func (l *lookup) earlier(matches func(search) bool) (search, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	for _, kept := range l.recent {
		if matches(kept) && time.Now().Before(kept.expires) {
			return kept, true
		}
	}
	return search{}, false
}

func (l *lookup) keep(found search) search {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	l.recent = slices.DeleteFunc(l.recent, func(kept search) bool { return now.After(kept.expires) })

	l.lastID++
	found.id = l.lastID
	found.expires = now.Add(hitLifetime)
	l.recent = append(l.recent, found)
	return found
}

// resultID names one hit in an address: search number and position.
func (s search) resultID(position int) string {
	return strconv.Itoa(s.id) + "-" + strconv.Itoa(position)
}

// chosen returns the hit behind a result ID, but only to the account that searched.
func (l *lookup) chosen(userID int64, resultID string) (source.Candidate, bool) {
	searchPart, positionPart, _ := strings.Cut(resultID, "-")
	searchID, searchErr := strconv.Atoi(searchPart)
	position, positionErr := strconv.Atoi(positionPart)
	if searchErr != nil || positionErr != nil {
		return source.Candidate{}, false
	}

	found, ok := l.earlier(func(s search) bool { return s.id == searchID && s.userID == userID })
	if !ok || position < 0 || position >= len(found.hits) {
		return source.Candidate{}, false
	}
	return found.hits[position], true
}

func (l *lookup) details(ctx context.Context, candidate source.Candidate) (perfume.Draft, error) {
	if candidate.Reference == "" {
		return perfume.Draft{}, source.ErrNoDetails
	}
	if candidate.Source == perfume.SourceFragella {
		return l.fragella.Details(ctx, candidate.Reference)
	}
	return l.scento.Details(ctx, candidate.Reference)
}
