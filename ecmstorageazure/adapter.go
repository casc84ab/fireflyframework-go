package ecmstorageazure

import (
	"context"
	"errors"
	"io"

	"github.com/fireflyframework/fireflyframework-go/ecm"
)

// ErrNotImplemented is returned by every method until the cloud SDK is wired.
var ErrNotImplemented = errors.New("firefly/ecmstorageazure: not yet implemented")

// Config carries the wiring needed by the production adapter.
type Config struct {
	Bucket    string
	Region    string
	AccessKey string
	SecretKey string
	Account   string // azure
	Key       string // azure
	Container string // azure
	Endpoint  string
}

// Store is the placeholder [ecm.ContentStore] adapter.
type Store struct{ cfg Config }

// New returns a placeholder Store.
func New(cfg Config) *Store { return &Store{cfg: cfg} }

// Name implements [ecm.ContentStore].
func (s *Store) Name() string { return "ecmstorageazure-stub" }

// Put implements [ecm.ContentStore].
func (s *Store) Put(_ context.Context, _ string, _ io.Reader) (int64, error) {
	return 0, ErrNotImplemented
}

// Get implements [ecm.ContentStore].
func (s *Store) Get(_ context.Context, _ string) (io.ReadCloser, error) {
	return nil, ErrNotImplemented
}

// Delete implements [ecm.ContentStore].
func (s *Store) Delete(_ context.Context, _ string) error { return ErrNotImplemented }

// Compile-time port assertion.
var _ ecm.ContentStore = (*Store)(nil)
