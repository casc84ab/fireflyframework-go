package ecmesignatureadobesign

import (
	"context"
	"errors"

	"github.com/fireflyframework/fireflyframework-go/ecm"
)

// ErrNotImplemented is returned by every method until the SaaS SDK is wired.
var ErrNotImplemented = errors.New("firefly/ecmesignatureadobesign: not yet implemented")

// Config carries the OAuth2 / JWT-grant wiring needed by the production adapter.
type Config struct {
	BaseURL        string
	ClientID       string
	ClientSecret   string
	IntegrationKey string
	UserGUID       string
}

// Provider is the placeholder [ecm.ESignatureProvider] adapter.
type Provider struct{ cfg Config }

// New returns a placeholder Provider.
func New(cfg Config) *Provider { return &Provider{cfg: cfg} }

// Name implements [ecm.ESignatureProvider].
func (p *Provider) Name() string { return "ecmesignatureadobesign-stub" }

// Create implements [ecm.ESignatureProvider].
func (p *Provider) Create(_ context.Context, _ ecm.SignatureRequest) (string, error) {
	return "", ErrNotImplemented
}

// Status implements [ecm.ESignatureProvider].
func (p *Provider) Status(_ context.Context, _ string) (ecm.SignatureStatus, error) {
	return "", ErrNotImplemented
}

// Cancel implements [ecm.ESignatureProvider].
func (p *Provider) Cancel(_ context.Context, _ string) error { return ErrNotImplemented }

// Compile-time port assertion.
var _ ecm.ESignatureProvider = (*Provider)(nil)
