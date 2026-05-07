package ecm

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"sync"
	"time"
)

// Service is the default [DocumentService] composing a [ContentStore]
// with an in-memory document index. Production services typically wire
// in a database-backed index instead.
type Service struct {
	content ContentStore
	mu      sync.RWMutex
	docs    map[string]Document
}

// NewService returns a Service backed by content.
func NewService(content ContentStore) *Service {
	return &Service{content: content, docs: make(map[string]Document)}
}

// Create implements [DocumentService].
func (s *Service) Create(ctx context.Context, doc Document, content io.Reader) (Document, error) {
	if doc.ID == "" {
		doc.ID = newID()
	}
	now := time.Now().UTC()
	if doc.CreatedAt.IsZero() {
		doc.CreatedAt = now
	}
	doc.UpdatedAt = now
	doc.Version = 1
	size, err := s.content.Put(ctx, doc.ID, content)
	if err != nil {
		return Document{}, err
	}
	doc.Size = size
	s.mu.Lock()
	s.docs[doc.ID] = doc
	s.mu.Unlock()
	return doc, nil
}

// Get implements [DocumentService].
func (s *Service) Get(_ context.Context, id string) (Document, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	doc, ok := s.docs[id]
	if !ok {
		return Document{}, ErrNotFound
	}
	return doc, nil
}

// Read implements [DocumentService].
func (s *Service) Read(ctx context.Context, id string) (io.ReadCloser, error) {
	if _, err := s.Get(ctx, id); err != nil {
		return nil, err
	}
	return s.content.Get(ctx, id)
}

// Delete implements [DocumentService].
func (s *Service) Delete(ctx context.Context, id string) error {
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	if err := s.content.Delete(ctx, id); err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.docs, id)
	s.mu.Unlock()
	return nil
}

func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
