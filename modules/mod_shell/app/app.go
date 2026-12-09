// Package app wires Tier-1 mod_shell runtime for leviathan.exe.
package app

import (
	"context"
	"fmt"

	"github.com/thulaen/leviathan/modules/mod_shell/internal/hookbus"
	"github.com/thulaen/leviathan/modules/mod_shell/internal/memstore"
	"github.com/thulaen/leviathan/modules/mod_shell/internal/registry"
	"github.com/thulaen/leviathan/modules/mod_shell/ports"
)

// App aggregates validated config with in-memory runtime stores.
type App struct {
	cfg      ports.PortableConfig
	jobs     *memstore.MemStore
	models   *registry.Registry
	hooks    *hookbus.Bus
	leases   *memstore.MemStore
	shutdown bool
}

// New validates config and builds empty runtime stores.
func New(cfg ports.PortableConfig) (*App, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &App{
		cfg:    cfg,
		jobs:   memstore.New(),
		models: registry.New(),
		hooks:  hookbus.New(),
		leases: memstore.New(),
	}, nil
}

// LoopbackAddr returns the validated host:port pair.
func (a *App) LoopbackAddr() string {
	return a.cfg.LoopbackAddr()
}

// Config returns a copy of the validated runtime envelope.
func (a *App) Config() ports.PortableConfig {
	return a.cfg
}

// IsShutdown reports whether Shutdown was requested.
func (a *App) IsShutdown() bool {
	return a.shutdown
}

// RequestShutdown flips the shutdown flag idempotently.
func (a *App) RequestShutdown() {
	a.shutdown = true
}

// Health counts jobs and leases for the console top bar.
func (a *App) Health(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("ctx: %w", err)
	}
	jobs, _, err := a.jobs.Count(ctx)
	if err != nil {
		return "", err
	}
	_, leases, err := a.leases.Count(ctx)
	if err != nil {
		return "", err
	}
	mods, plugs, err := a.models.Count(ctx)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(
		"jobs=%d leases=%d models=%d plugins=%d shut=%v",
		jobs,
		leases,
		mods,
		plugs,
		a.shutdown,
	), nil
}
