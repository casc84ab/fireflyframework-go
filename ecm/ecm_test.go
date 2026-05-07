package ecm

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"testing"
)

func TestServiceCRUD(t *testing.T) {
	dir := t.TempDir()
	svc := NewService(NewLocalStore(dir))
	ctx := context.Background()

	doc, err := svc.Create(ctx, Document{Name: "spec.txt", MimeType: "text/plain"}, bytes.NewReader([]byte("hello firefly")))
	if err != nil {
		t.Fatal(err)
	}
	if doc.ID == "" || doc.Size != int64(len("hello firefly")) {
		t.Fatalf("doc: %+v", doc)
	}

	got, err := svc.Get(ctx, doc.ID)
	if err != nil || got.Name != "spec.txt" {
		t.Fatalf("get: %+v %v", got, err)
	}

	r, err := svc.Read(ctx, doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	body, _ := io.ReadAll(r)
	if string(body) != "hello firefly" {
		t.Fatalf("body: %s", body)
	}

	if err := svc.Delete(ctx, doc.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, doc.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("expected not found after delete")
	}
	// File should also be gone.
	if _, err := os.Stat(dir + "/" + doc.ID); !os.IsNotExist(err) {
		t.Fatal("file remained after delete")
	}
}
