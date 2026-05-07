package ecm

import (
	"context"
	"errors"
	"io"
	"time"
)

// ErrNotFound is the canonical missing-entity error.
var ErrNotFound = errors.New("firefly/ecm: not found")

// Document is the document-record metadata.
type Document struct {
	ID        string         `json:"id"`
	FolderID  string         `json:"folderId,omitempty"`
	Name      string         `json:"name"`
	MimeType  string         `json:"mimeType"`
	Size      int64          `json:"size"`
	Tags      []string       `json:"tags,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	Version   int            `json:"version"`
}

// Folder is a container of documents.
type Folder struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	ParentID  string    `json:"parentId,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// ContentStore is the binary-content port — abstracted so the same
// document service can swap between local-disk, S3, or Azure Blob.
type ContentStore interface {
	Put(ctx context.Context, key string, r io.Reader) (size int64, err error)
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
	Name() string
}

// DocumentService is the document-record CRUD port.
type DocumentService interface {
	Create(ctx context.Context, doc Document, content io.Reader) (Document, error)
	Get(ctx context.Context, id string) (Document, error)
	Read(ctx context.Context, id string) (io.ReadCloser, error)
	Delete(ctx context.Context, id string) error
}

// SignatureRequest is the universal e-signature creation envelope.
type SignatureRequest struct {
	DocumentID string   `json:"documentId"`
	Signers    []string `json:"signers"` // email addresses
	Title      string   `json:"title"`
	Provider   string   `json:"provider"` // docusign | adobesign | logalty
}

// SignatureStatus enumerates the canonical states a signature flow
// transitions through. Wire-compatible with the Java/.NET ports.
type SignatureStatus string

const (
	SignaturePending  SignatureStatus = "pending"
	SignatureSigned   SignatureStatus = "signed"
	SignatureDeclined SignatureStatus = "declined"
	SignatureExpired  SignatureStatus = "expired"
)

// ESignatureProvider is the e-signature port.
type ESignatureProvider interface {
	Create(ctx context.Context, req SignatureRequest) (id string, err error)
	Status(ctx context.Context, id string) (SignatureStatus, error)
	Cancel(ctx context.Context, id string) error
	Name() string
}
