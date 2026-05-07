package client

import "errors"

// ErrTransportNotRegistered is returned by the SOAP / gRPC / WebSocket
// builder placeholders shipped with the framework. Production-ready
// adapters live in dedicated modules (planned: client-soap, client-grpc,
// client-ws) that satisfy the same Builder shape.
var ErrTransportNotRegistered = errors.New("firefly/client: transport adapter not registered")

// NewSOAP / NewGRPC / NewWebSocket are the canonical entry points for
// the non-REST transports. They return ErrTransportNotRegistered until
// a concrete transport module is wired in by the application.
func NewSOAP(_ string) error      { return ErrTransportNotRegistered }
func NewGRPC(_ string) error      { return ErrTransportNotRegistered }
func NewWebSocket(_ string) error { return ErrTransportNotRegistered }
