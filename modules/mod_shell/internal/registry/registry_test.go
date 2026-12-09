package registry_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/thulaen/leviathan/modules/mod_shell/internal/registry"
	"github.com/thulaen/leviathan/modules/mod_shell/ports"
)

func validModel() ports.ModelRecord {
	return ports.ModelRecord{
		ModelID:      "qwen3-embedding-0.6b",
		SlotKey:      ports.SlotEmbedding,
		Format:       ports.FormatONNX,
		VaultRelPath: "models/qwen3-embedding-0.6b/model.onnx",
		Sha256Digest: strings.Repeat("a7", 32),
		VectorDims:   1024,
		DiskBytes:    1200000000,
		IsActive:     true,
		ActiveLeases: 0,
		FencingToken: 7,
	}
}

func validPlugin() ports.PluginRecord {
	return ports.PluginRecord{
		PluginID:    "trim-lower",
		Kind:        ports.PluginEngine,
		Version:     "1.0.0",
		ArtifactSHA: strings.Repeat("b8", 32),
		Capability:  []string{"hook.register"},
		Hooks:       []string{"corpus.filter.normalize_url"},
		TimeoutMs:   5,
		MemoryMB:    16,
		FaultCount:  0,
		BreakerOpen: false,
		FencingTok:  4,
	}
}

func TestRegistryErrorMessage(t *testing.T) {
	t.Parallel()
	if got := registry.ErrNotFound.Error(); got == "" {
		t.Fatal("RegistryError.Error() returned empty string")
	}
	if got := registry.ErrStale.Error(); got == "" {
		t.Fatal("RegistryError.Error() returned empty string")
	}
}

func TestRegisterLoadModel(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := registry.New()
	if err := r.RegisterModel(ctx, validModel()); err != nil {
		t.Fatalf("register error = %v", err)
	}
	got, err := r.LoadModel(ctx, "qwen3-embedding-0.6b")
	if err != nil {
		t.Fatalf("load error = %v", err)
	}
	if got.VectorDims != 1024 {
		t.Fatalf("dims = %d, want 1024", got.VectorDims)
	}
	next := validModel()
	next.FencingToken = 8
	if err := r.RegisterModel(ctx, next); err != nil {
		t.Fatalf("monotonic error = %v", err)
	}
	stale := validModel()
	stale.FencingToken = 1
	if err := r.RegisterModel(ctx, stale); !errors.Is(
		err,
		registry.ErrStale,
	) {
		t.Fatalf("stale error = %v", err)
	}
	bad := validModel()
	bad.Format = "PT"
	if err := r.RegisterModel(ctx, bad); err == nil {
		t.Fatal("expected validation error")
	}
	if _, err := r.LoadModel(ctx, "missing"); !errors.Is(
		err,
		registry.ErrNotFound,
	) {
		t.Fatalf("missing error = %v", err)
	}
	if _, err := r.LoadModel(ctx, " "); !errors.Is(
		err,
		registry.ErrNotFound,
	) {
		t.Fatalf("empty id error = %v", err)
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if err := r.RegisterModel(canceled, validModel()); err == nil {
		t.Fatal("expected canceled register error")
	}
	if _, err := r.LoadModel(canceled, "x"); err == nil {
		t.Fatal("expected canceled load error")
	}
}

func TestRegisterLoadPlugin(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := registry.New()
	if err := r.RegisterPlugin(ctx, validPlugin()); err != nil {
		t.Fatalf("register error = %v", err)
	}
	got, err := r.LoadPlugin(ctx, "trim-lower")
	if err != nil {
		t.Fatalf("load error = %v", err)
	}
	if got.TimeoutMs != 5 {
		t.Fatalf("timeout = %d", got.TimeoutMs)
	}
	next := validPlugin()
	next.FencingTok = 5
	if err := r.RegisterPlugin(ctx, next); err != nil {
		t.Fatalf("monotonic error = %v", err)
	}
	stale := validPlugin()
	stale.FencingTok = 1
	if err := r.RegisterPlugin(ctx, stale); !errors.Is(
		err,
		registry.ErrStale,
	) {
		t.Fatalf("stale error = %v", err)
	}
	bad := validPlugin()
	bad.Kind = "BOGUS"
	if err := r.RegisterPlugin(ctx, bad); err == nil {
		t.Fatal("expected validation error")
	}
	if _, err := r.LoadPlugin(ctx, "missing"); !errors.Is(
		err,
		registry.ErrNotFound,
	) {
		t.Fatalf("missing error = %v", err)
	}
}

func TestTripFault(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := registry.New()
	if err := r.RegisterPlugin(ctx, validPlugin()); err != nil {
		t.Fatalf("register error = %v", err)
	}
	tripped, err := r.TripFault(ctx, "trim-lower")
	if err != nil {
		t.Fatalf("trip error = %v", err)
	}
	if tripped.FaultCount != 1 {
		t.Fatalf("faults = %d", tripped.FaultCount)
	}
	if _, err := r.TripFault(ctx, "missing"); !errors.Is(
		err,
		registry.ErrNotFound,
	) {
		t.Fatalf("trip missing error = %v", err)
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if err := r.RegisterPlugin(canceled, validPlugin()); err == nil {
		t.Fatal("expected canceled register error")
	}
	if _, err := r.LoadPlugin(canceled, "x"); err == nil {
		t.Fatal("expected canceled load error")
	}
	if _, err := r.TripFault(canceled, "trim-lower"); err == nil {
		t.Fatal("expected canceled trip error")
	}
}

func TestRegistryCount(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := registry.New()
	mods, plugs, err := r.Count(ctx)
	if err != nil {
		t.Fatalf("empty count error = %v", err)
	}
	if mods != 0 || plugs != 0 {
		t.Fatalf("empty = %d/%d", mods, plugs)
	}
	if err := r.RegisterModel(ctx, validModel()); err != nil {
		t.Fatalf("model error = %v", err)
	}
	if err := r.RegisterPlugin(ctx, validPlugin()); err != nil {
		t.Fatalf("plugin error = %v", err)
	}
	mods, plugs, err = r.Count(ctx)
	if err != nil {
		t.Fatalf("count error = %v", err)
	}
	if mods != 1 || plugs != 1 {
		t.Fatalf("counts = %d/%d, want 1/1", mods, plugs)
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if _, _, err := r.Count(canceled); err == nil {
		t.Fatal("expected canceled count error")
	}
	if _, err := r.LoadPlugin(ctx, ""); !errors.Is(
		err,
		registry.ErrNotFound,
	) {
		t.Fatalf("empty id error = %v", err)
	}
}
