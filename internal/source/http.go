package source

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	requestTimeout = 10 * time.Second
	maxAnswerBytes = 1 << 20
)

// StatusError is an answer other than 200. It counts as ErrUnavailable unless a source knows better.
type StatusError struct{ Code int }

func (e *StatusError) Error() string { return fmt.Sprintf("source: status %d", e.Code) }

func (e *StatusError) Unwrap() error { return ErrUnavailable }

// NewHTTPClient never follows a redirect to another host, so an API key cannot leak.
func NewHTTPClient() *http.Client {
	return &http.Client{Timeout: requestTimeout, CheckRedirect: stayOnHost}
}

func stayOnHost(next *http.Request, previous []*http.Request) error {
	first := previous[0].URL
	leaves := next.URL.Host != first.Host || next.URL.Scheme != first.Scheme
	if leaves || len(previous) > 3 {
		return errors.New("redirect refused")
	}
	return nil
}

// GetBytes fetches address and reads at most limit bytes. A longer answer is an error.
func GetBytes(ctx context.Context, client *http.Client, address string, header http.Header, limit int64) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	if header != nil {
		request.Header = header
	}

	response, err := client.Do(request) //nolint:gosec // Die Adresse beginnt mit einer festen Basis bzw. ist auf den Bild-Host geprüft
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, &StatusError{Code: response.StatusCode}
	}

	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("%w: read answer: %w", ErrUnavailable, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%w: answer longer than %d bytes", ErrUnavailable, limit)
	}
	return data, nil
}

func GetJSON(ctx context.Context, client *http.Client, address string, header http.Header, target any) error {
	data, err := GetBytes(ctx, client, address, header, maxAnswerBytes)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("%w: decode answer: %w", ErrUnavailable, err)
	}
	return nil
}
