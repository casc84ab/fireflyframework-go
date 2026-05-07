package idp

import (
	"context"
	"errors"
	"time"
)

// ErrInvalidCredentials is the canonical login-failure error.
var ErrInvalidCredentials = errors.New("firefly/idp: invalid credentials")

// ErrUserNotFound is returned by lookups against a missing user.
var ErrUserNotFound = errors.New("firefly/idp: user not found")

// User is the IDP-agnostic user view returned by the port.
type User struct {
	ID         string         `json:"id"`
	Username   string         `json:"username"`
	Email      string         `json:"email,omitempty"`
	Roles      []string       `json:"roles,omitempty"`
	Attributes map[string]any `json:"attributes,omitempty"`
	Enabled    bool           `json:"enabled"`
	CreatedAt  time.Time      `json:"createdAt"`
}

// Token is the unified token envelope. Wire-shape matches the OIDC
// token endpoint response so SDKs can transparently swap providers.
type Token struct {
	AccessToken  string    `json:"access_token"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int64     `json:"expires_in"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	IDToken      string    `json:"id_token,omitempty"`
	Scope        string    `json:"scope,omitempty"`
	IssuedAt     time.Time `json:"issued_at"`
}

// Adapter is the IDP port — every concrete provider satisfies it.
type Adapter interface {
	Login(ctx context.Context, username, password string) (Token, error)
	Refresh(ctx context.Context, refreshToken string) (Token, error)
	Validate(ctx context.Context, accessToken string) (User, error)
	GetUser(ctx context.Context, id string) (User, error)
	CreateUser(ctx context.Context, u User, password string) (User, error)
	UpdateUser(ctx context.Context, u User) (User, error)
	DeleteUser(ctx context.Context, id string) error
	Name() string
}
