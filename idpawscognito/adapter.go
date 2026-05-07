package idpawscognito

import (
	"context"
	"errors"

	"github.com/fireflyframework/fireflyframework-go/idp"
)

// ErrNotImplemented is returned by every method until the adapter ships.
var ErrNotImplemented = errors.New("firefly/idpawscognito: not yet implemented")

// Config carries the wiring needed by the production adapter.
type Config struct {
	BaseURL      string
	Realm        string
	ClientID     string
	ClientSecret string
	Tenant       string
	UserPoolID   string
	Region       string
}

// Adapter is the placeholder [idp.Adapter] for awscognito.
type Adapter struct{ cfg Config }

// New returns a placeholder Adapter.
func New(cfg Config) *Adapter { return &Adapter{cfg: cfg} }

// Name implements [idp.Adapter].
func (a *Adapter) Name() string { return "awscognito-stub" }

// Login implements [idp.Adapter].
func (a *Adapter) Login(_ context.Context, _, _ string) (idp.Token, error) {
	return idp.Token{}, ErrNotImplemented
}

// Refresh implements [idp.Adapter].
func (a *Adapter) Refresh(_ context.Context, _ string) (idp.Token, error) {
	return idp.Token{}, ErrNotImplemented
}

// Validate implements [idp.Adapter].
func (a *Adapter) Validate(_ context.Context, _ string) (idp.User, error) {
	return idp.User{}, ErrNotImplemented
}

// GetUser implements [idp.Adapter].
func (a *Adapter) GetUser(_ context.Context, _ string) (idp.User, error) {
	return idp.User{}, ErrNotImplemented
}

// CreateUser implements [idp.Adapter].
func (a *Adapter) CreateUser(_ context.Context, _ idp.User, _ string) (idp.User, error) {
	return idp.User{}, ErrNotImplemented
}

// UpdateUser implements [idp.Adapter].
func (a *Adapter) UpdateUser(_ context.Context, _ idp.User) (idp.User, error) {
	return idp.User{}, ErrNotImplemented
}

// DeleteUser implements [idp.Adapter].
func (a *Adapter) DeleteUser(_ context.Context, _ string) error { return ErrNotImplemented }
