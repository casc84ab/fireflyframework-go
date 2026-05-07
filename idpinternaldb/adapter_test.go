package idpinternaldb

import (
	"context"
	"errors"
	"testing"

	"github.com/fireflyframework/fireflyframework-go/idp"
)

func TestAdapterFlow(t *testing.T) {
	ctx := context.Background()
	a := New(Config{JWTSecret: []byte("super-secret"), TokenTTL: 0, Issuer: "test"})
	u := idp.User{Username: "alice", Email: "alice@example.com", Roles: []string{"user"}, Enabled: true}
	created, err := a.CreateUser(ctx, u, "Hunter-2-pass!")
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == "" {
		t.Fatal("id not set")
	}

	if _, err := a.Login(ctx, "alice", "wrong"); !errors.Is(err, idp.ErrInvalidCredentials) {
		t.Fatalf("bad password: %v", err)
	}
	tok, err := a.Login(ctx, "alice", "Hunter-2-pass!")
	if err != nil {
		t.Fatal(err)
	}
	if tok.AccessToken == "" {
		t.Fatal("token empty")
	}

	user, err := a.Validate(ctx, tok.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	if user.Username != "alice" {
		t.Fatalf("username: %s", user.Username)
	}

	if _, err := a.Refresh(ctx, tok.RefreshToken); err != nil {
		t.Fatalf("refresh: %v", err)
	}

	if err := a.DeleteUser(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := a.GetUser(ctx, created.ID); !errors.Is(err, idp.ErrUserNotFound) {
		t.Fatalf("expected NotFound: %v", err)
	}
}

func TestAdapterImplementsPort(t *testing.T) {
	var _ idp.Adapter = New(Config{JWTSecret: []byte("k")})
}
