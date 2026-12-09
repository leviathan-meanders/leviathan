package hookbus_test

import (
	"context"
	"errors"
	"testing"

	"github.com/thulaen/leviathan/modules/mod_shell/internal/hookbus"
	"github.com/thulaen/leviathan/modules/mod_shell/ports"
)

func validReg() ports.HookRegistration {
	return ports.HookRegistration{
		HookName:  "corpus.filter.normalize_url",
		Kind:      ports.HookFilter,
		ModID:     "trim-lower",
		Priority:  100,
		TimeoutMs: 5,
		MemoryMB:  16,
	}
}

func validEvent() ports.HookEvent {
	return ports.HookEvent{
		HookName:       "corpus.filter.normalize_url",
		Kind:           ports.HookFilter,
		PayloadJSON:    "{}",
		IdempotencyKey: "evt-001",
		FencingToken:   3,
	}
}

func TestBusErrorMessage(t *testing.T) {
	t.Parallel()
	if got := hookbus.ErrNotFound.Error(); got == "" {
		t.Fatal("BusError.Error() returned empty string")
	}
}

func TestRegisterAndList(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := hookbus.New()
	low := validReg()
	low.Priority = 200
	low.ModID = "zeta"
	high := validReg()
	high.Priority = 10
	high.ModID = "alpha"
	if err := b.Register(ctx, low); err != nil {
		t.Fatalf("register low error = %v", err)
	}
	if err := b.Register(ctx, high); err != nil {
		t.Fatalf("register high error = %v", err)
	}
	got, err := b.List(ctx, "corpus.filter.normalize_url")
	if err != nil {
		t.Fatalf("list error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0].ModID != "alpha" || got[1].ModID != "zeta" {
		t.Fatalf("order = %q,%q", got[0].ModID, got[1].ModID)
	}
	if _, err := b.List(ctx, "bogus"); !errors.Is(
		err,
		hookbus.ErrNotFound,
	) {
		t.Fatalf("bogus error = %v", err)
	}
	if _, err := b.List(ctx, "missing.hook"); !errors.Is(
		err,
		hookbus.ErrNotFound,
	) {
		t.Fatalf("missing error = %v", err)
	}
	if err := b.Register(ctx, ports.HookRegistration{}); err == nil {
		t.Fatal("expected validation error")
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if err := b.Register(canceled, validReg()); err == nil {
		t.Fatal("expected canceled register error")
	}
	if _, err := b.List(canceled, "corpus.filter.normalize_url"); err == nil {
		t.Fatal("expected canceled list error")
	}
}

func TestDispatch(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := hookbus.New()
	n, err := b.Dispatch(ctx, validEvent())
	if err != nil {
		t.Fatalf("empty dispatch error = %v", err)
	}
	if n != 0 {
		t.Fatalf("empty fanout = %d, want 0", n)
	}
	if err := b.Register(ctx, validReg()); err != nil {
		t.Fatalf("register error = %v", err)
	}
	n, err = b.Dispatch(ctx, validEvent())
	if err != nil {
		t.Fatalf("dispatch error = %v", err)
	}
	if n != 1 {
		t.Fatalf("fanout = %d, want 1", n)
	}
	bad := validEvent()
	bad.HookName = "BAD"
	if _, err := b.Dispatch(ctx, bad); err == nil {
		t.Fatal("expected bad event error")
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if _, err := b.Dispatch(canceled, validEvent()); err == nil {
		t.Fatal("expected canceled dispatch error")
	}
}

func TestCountAndHas(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := hookbus.New()
	total, hooks, err := b.Count(ctx)
	if err != nil {
		t.Fatalf("empty count error = %v", err)
	}
	if total != 0 || hooks != 0 {
		t.Fatalf("empty = %d/%d", total, hooks)
	}
	if err := b.Register(ctx, validReg()); err != nil {
		t.Fatalf("register error = %v", err)
	}
	second := validReg()
	second.ModID = "second"
	second.Priority = 50
	if err := b.Register(ctx, second); err != nil {
		t.Fatalf("second error = %v", err)
	}
	total, hooks, err = b.Count(ctx)
	if err != nil {
		t.Fatalf("count error = %v", err)
	}
	if total != 2 || hooks != 1 {
		t.Fatalf("counts = %d/%d, want 2/1", total, hooks)
	}
	ok, err := b.Has(ctx, "corpus.filter.normalize_url", "trim-lower")
	if err != nil {
		t.Fatalf("has error = %v", err)
	}
	if !ok {
		t.Fatal("expected has true")
	}
	ok, err = b.Has(ctx, "corpus.filter.normalize_url", "missing")
	if err != nil {
		t.Fatalf("missing has error = %v", err)
	}
	if ok {
		t.Fatal("expected has false")
	}
	if _, err := b.Has(ctx, "BAD", "x"); !errors.Is(
		err,
		hookbus.ErrNotFound,
	) {
		t.Fatalf("bad hook error = %v", err)
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if _, _, err := b.Count(canceled); err == nil {
		t.Fatal("expected canceled count error")
	}
	if _, err := b.Has(canceled, "a.b", "m"); err == nil {
		t.Fatal("expected canceled has error")
	}
}
