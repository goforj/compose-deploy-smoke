package http

import (
	"context"
	"goforj.dev/lighthouse"
	"strings"

	"example.com/mvpci/internal/runtime"
	"goforj.dev/env/v3"
)

// RuntimeConfig describes HTTP runtime execution settings.
type RuntimeConfig struct {
	Host                   string
	Port                   string
	DisableMetricsEndpoint bool
}

// Runtime executes the HTTP runtime with standalone-host compatible behavior.
type Runtime struct {
	server     *Server
	lighthouse *LighthouseRuntime
	config     RuntimeConfig
}

// NewRuntime creates a hostable HTTP runtime.
func NewRuntime(
	server *Server,
	lighthouse *LighthouseRuntime,
) *Runtime {
	return &Runtime{
		server:     server,
		lighthouse: lighthouse,
		config:     defaultRuntimeConfig(),
	}
}

// Identity returns the logical runtime identity for the HTTP runtime.
func (*Runtime) Identity() runtime.RuntimeIdentity {
	return runtime.RuntimeIdentity{Name: "http", Label: "http"}
}

// Run executes the HTTP runtime with its default config.
func (r *Runtime) Run(ctx context.Context) error {
	return r.RunWithConfig(ctx, r.config)
}

// Hosted uses the App host's metrics endpoint when this optional runtime participates.
func (r *Runtime) Hosted() runtime.Runtime {
	if r == nil {
		return nil
	}
	return runtime.RuntimeFunc{
		RuntimeIdentity: r.Identity(),
		RunFn: func(ctx context.Context) error {
			return r.RunWithConfig(ctx, RuntimeConfig{DisableMetricsEndpoint: true})
		},
	}
}

// RunWithConfig executes the HTTP runtime with explicit config.
func (r *Runtime) RunWithConfig(ctx context.Context, cfg RuntimeConfig) error {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx = runtime.WithSource(ctx, runtime.SourceHTTP)
	cfg = inheritRuntimeConfig(cfg, r.config)
	r.lighthouse.Start(ctx, r.server.logger)
	return r.server.Serve(ctx, cfg.Host, cfg.Port)
}

// inheritRuntimeConfig keeps sparse aggregate-run overrides from discarding listener defaults captured during construction.
func inheritRuntimeConfig(cfg RuntimeConfig, defaults RuntimeConfig) RuntimeConfig {
	if strings.TrimSpace(cfg.Host) == "" {
		cfg.Host = defaults.Host
	}
	if strings.TrimSpace(cfg.Port) == "" {
		cfg.Port = defaults.Port
	}
	return normalizeRuntimeConfig(cfg)
}

// defaultRuntimeConfig builds the HTTP defaults shared by direct and hosted execution.
func defaultRuntimeConfig() RuntimeConfig {
	return normalizeRuntimeConfig(RuntimeConfig{
		Host: env.Get("API_HTTP_HOST", "0.0.0.0"),
		Port: runtime.HTTPPort(),
	})
}

// normalizeRuntimeConfig prevents empty command flags from erasing environment-derived runtime defaults.
func normalizeRuntimeConfig(cfg RuntimeConfig) RuntimeConfig {
	cfg.Host = strings.TrimSpace(cfg.Host)
	if cfg.Host == "" {
		cfg.Host = "0.0.0.0"
	}
	cfg.Port = strings.TrimSpace(cfg.Port)
	if cfg.Port == "" {
		cfg.Port = runtime.HTTPPort()
	}
	return cfg
}

// LighthouseRuntime connects this process to the framework console.
type LighthouseRuntime = lighthouse.HTTPAgent
