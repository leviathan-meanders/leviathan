package app_test

import (
	"context"
	"strings"
	"testing"

	"github.com/thulaen/leviathan/modules/mod_shell/app"
	"github.com/thulaen/leviathan/modules/mod_shell/ports"
)

func TestNewRejectsBadConfig(t *testing.T) {
	t.Parallel()
	bad := ports.DefaultPortableConfig()
	bad.Server.LoopbackHost = "0.0.0.0"
	if _, err := app.New(bad); err == nil {
		t.Fatal("expected invalid host error")
	}
}

func TestLoopbackConfigShutdown(t *testing.T) {
	t.Parallel()
	cfg := ports.DefaultPortableConfig()
	a, err := app.New(cfg)
	if err != nil {
		t.Fatalf("New error = %v", err)
	}
	if got := a.LoopbackAddr(); got != "127.0.0.1:7777" {
		t.Fatalf("addr = %q", got)
	}
	if got := a.Config(); got.Server.LoopbackPort != 7777 {
		t.Fatalf("port = %d", got.Server.LoopbackPort)
	}
	if a.IsShutdown() {
		t.Fatal("fresh app must not be shutdown")
	}
	a.RequestShutdown()
	if !a.IsShutdown() {
		t.Fatal("shutdown flag must be true")
	}
	a.RequestShutdown()
	if !a.IsShutdown() {
		t.Fatal("second shutdown must stay true")
	}
}

func TestHealthEmptyAndCanceled(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, err := app.New(ports.DefaultPortableConfig())
	if err != nil {
		t.Fatalf("New error = %v", err)
	}
	got, err := a.Health(ctx)
	if err != nil {
		t.Fatalf("Health error = %v", err)
	}
	for _, want := range []string{"jobs=0", "leases=0", "models=0"} {
		if !strings.Contains(got, want) {
			t.Fatalf("health %q must contain %q", got, want)
		}
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if _, err := a.Health(canceled); err == nil {
		t.Fatal("expected canceled health error")
	}
}
