package client

import "errors"

// ErrTransportNotRegistered is returned by the SOAP / gRPC / WebSocket
// builder placeholders shipped with the framework. Production-ready
// adapters live in dedicated modules (planned: client-soap, client-grpc,
// client-ws) that satisfy the same Builder shape.
var ErrTransportNotRegistered = errors.New("firefly/client: transport adapter not registered")

// NewSOAP is the placeholder builder for SOAP — returns
// [ErrTransportNotRegistered] until the dedicated SOAP transport module
// is wired into the application.
func NewSOAP(_ string) error { return ErrTransportNotRegistered }

// NewGRPC is the placeholder builder for gRPC — returns
// [ErrTransportNotRegistered] until the dedicated gRPC transport module
// is wired into the application.
func NewGRPC(_ string) error { return ErrTransportNotRegistered }

// NewWebSocket is the placeholder builder for WebSocket — returns
// [ErrTransportNotRegistered] until the dedicated WebSocket transport
// module is wired into the application.
func NewWebSocket(_ string) error { return ErrTransportNotRegistered }
