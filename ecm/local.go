package ecm

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// LocalStore is the default [ContentStore] backed by a directory on
// the local filesystem. Suitable for development and single-instance
// deployments.
type LocalStore struct {
	root string
	mu   sync.Mutex
}

// NewLocalStore returns a LocalStore rooted at root. The directory is
// created on first write.
func NewLocalStore(root string) *LocalStore { return &LocalStore{root: root} }

// Name implements [ContentStore].
func (l *LocalStore) Name() string { return "local-fs" }

// Put implements [ContentStore].
func (l *LocalStore) Put(_ context.Context, key string, r io.Reader) (int64, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	path := filepath.Join(l.root, key)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return 0, err
	}
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()
	return io.Copy(f, r)
}

// Get implements [ContentStore].
func (l *LocalStore) Get(_ context.Context, key string) (io.ReadCloser, error) {
	f, err := os.Open(filepath.Join(l.root, key))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return f, nil
}

// Delete implements [ContentStore].
func (l *LocalStore) Delete(_ context.Context, key string) error {
	err := os.Remove(filepath.Join(l.root, key))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
