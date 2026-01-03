// Package observability provides a unified interface for application observability
// including distributed tracing and structured logging with trace correlation.
package observability

import (
	"context"
	"fmt"
)

// Config holds the configuration for observability components.
type Config struct {
	ServiceName    string
	ServiceVersion string
	OTLPEndpoint   string
}

// Provider manages all observability components.
type Provider struct {
	config   Config
	tracer   *Tracer
	logger   *Logger
	shutdown func(context.Context) error
}

// New creates a new observability provider with the given configuration.
func New(ctx context.Context, cfg Config) (*Provider, error) {
	if cfg.ServiceName == "" {
		return nil, fmt.Errorf("service name is required")
	}
	if cfg.ServiceVersion == "" {
		cfg.ServiceVersion = "0.0.0"
	}
	if cfg.OTLPEndpoint == "" {
		cfg.OTLPEndpoint = "localhost:4317"
	}

	// Initialize tracer
	tracer, shutdown, err := NewTracer(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize tracer: %w", err)
	}

	// Initialize logger
	logger := NewLogger(cfg.ServiceName)

	return &Provider{
		config:   cfg,
		tracer:   tracer,
		logger:   logger,
		shutdown: shutdown,
	}, nil
}

// Tracer returns the tracer instance.
func (p *Provider) Tracer() *Tracer {
	return p.tracer
}

// Logger returns the logger instance.
func (p *Provider) Logger() *Logger {
	return p.logger
}

// Shutdown gracefully shuts down all observability components.
func (p *Provider) Shutdown(ctx context.Context) error {
	if p.shutdown != nil {
		return p.shutdown(ctx)
	}
	return nil
}
