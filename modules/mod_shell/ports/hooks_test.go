package ports_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/thulaen/leviathan/modules/mod_shell/ports"
)

func validHookRegistration() ports.HookRegistration {
	return ports.HookRegistration{
		HookName:  "corpus.filter.normalize_url",
		Kind:      ports.HookFilter,
		ModID:     "trim-lower",
		Priority:  100,
		TimeoutMs: 5,
		MemoryMB:  16,
	}
}

func validHookEvent() ports.HookEvent {
	return ports.HookEvent{
		HookName:       "corpus.filter.normalize_url",
		Kind:           ports.HookFilter,
		PayloadJSON:    "{}",
		IdempotencyKey: "evt-001",
		FencingToken:   3,
	}
}

func TestHookErrorMessage(t *testing.T) {
	t.Parallel()
	if got := ports.ErrInvalidPriority.Error(); got == "" {
		t.Fatal("HookError.Error() returned empty string")
	}
}

func TestIsValidHookName(t *testing.T) {
	t.Parallel()
	valid := []string{
		"corpus.filter.normalize_url",
		"gate.filter.effective_rules",
		"a.b",
	}
	for _, n := range valid {
		if !ports.IsValidHookName(n) {
			t.Fatalf("name %q must be valid", n)
		}
	}
	invalid := []string{
		"",
		" ",
		"nodot",
		".lead",
		"trail.",
		"UPPER.filter",
		"bad-name.filter",
		" spaced.filter",
		"trail.filter ",
		strings.Repeat("a", 127) + ".b",
	}
	for _, n := range invalid {
		if ports.IsValidHookName(n) {
			t.Fatalf("name %q must be invalid", n)
		}
	}
}

func TestIsValidModID(t *testing.T) {
	t.Parallel()
	if !ports.IsValidModID("trim-lower_01") {
		t.Fatal("mod id must be valid")
	}
	invalid := []string{
		"",
		"UPPER",
		"bad id",
		"bad.id",
		strings.Repeat("m", 65),
	}
	for _, id := range invalid {
		if ports.IsValidModID(id) {
			t.Fatalf("mod %q must be invalid", id)
		}
	}
}

func TestValidateRegistration(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		mutate func(*ports.HookRegistration)
		want   error
	}{
		{"empty_name", func(r *ports.HookRegistration) {
			r.HookName = " "
		}, ports.ErrEmptyHookName},
		{"bad_name", func(r *ports.HookRegistration) {
			r.HookName = "BADNAME"
		}, ports.ErrInvalidHookName},
		{"bad_kind", func(r *ports.HookRegistration) {
			r.Kind = ports.HookKind("BOGUS")
		}, ports.ErrInvalidHookKind},
		{"low_prio", func(r *ports.HookRegistration) {
			r.Priority = 0
		}, ports.ErrInvalidPriority},
		{"high_prio", func(r *ports.HookRegistration) {
			r.Priority = 1000
		}, ports.ErrInvalidPriority},
		{"empty_mod", func(r *ports.HookRegistration) {
			r.ModID = " "
		}, ports.ErrEmptyModID},
		{"bad_mod", func(r *ports.HookRegistration) {
			r.ModID = "BAD MOD"
		}, ports.ErrInvalidModID},
		{"bad_timeout", func(r *ports.HookRegistration) {
			r.TimeoutMs = 6
		}, ports.ErrInvalidTimeout},
		{"bad_memory", func(r *ports.HookRegistration) {
			r.MemoryMB = 17
		}, ports.ErrInvalidMemoryMB},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			reg := validHookRegistration()
			tc.mutate(&reg)
			err := ports.ValidateRegistration(reg)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
	if err := ports.ValidateRegistration(validHookRegistration()); err != nil {
		t.Fatalf("valid registration error = %v", err)
	}
	action := validHookRegistration()
	action.Kind = ports.HookAction
	if err := ports.ValidateRegistration(action); err != nil {
		t.Fatalf("action registration error = %v", err)
	}
}

func TestValidateEvent(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateEvent(validHookEvent()); err != nil {
		t.Fatalf("valid event error = %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*ports.HookEvent)
		want   error
	}{
		{"empty_name", func(e *ports.HookEvent) {
			e.HookName = ""
		}, ports.ErrEmptyHookName},
		{"bad_name", func(e *ports.HookEvent) {
			e.HookName = "BADNAME"
		}, ports.ErrInvalidHookName},
		{"bad_kind", func(e *ports.HookEvent) {
			e.Kind = ports.HookKind("BOGUS")
		}, ports.ErrInvalidHookKind},
		{"big_payload", func(e *ports.HookEvent) {
			e.PayloadJSON = strings.Repeat("x", 65537)
		}, ports.ErrOversizedHook},
		{"empty_key", func(e *ports.HookEvent) {
			e.IdempotencyKey = " "
		}, ports.ErrEmptyHookName},
		{"bad_fence", func(e *ports.HookEvent) {
			e.FencingToken = 0
		}, ports.ErrInvalidHookFence},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			evt := validHookEvent()
			tc.mutate(&evt)
			if err := ports.ValidateEvent(evt); !errors.Is(
				err,
				tc.want,
			) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestSortRegistrations(t *testing.T) {
	t.Parallel()
	a := validHookRegistration()
	a.Priority = 200
	a.ModID = "zeta"
	b := validHookRegistration()
	b.Priority = 10
	b.ModID = "alpha"
	c := validHookRegistration()
	c.Priority = 10
	c.ModID = "beta"
	in := []ports.HookRegistration{a, b, c}
	got := ports.SortRegistrations(in)
	if len(got) != 3 {
		t.Fatalf("sorted len = %d, want 3", len(got))
	}
	if got[0].ModID != "alpha" || got[1].ModID != "beta" {
		t.Fatalf("tie-break order = %q,%q", got[0].ModID, got[1].ModID)
	}
	if got[2].ModID != "zeta" {
		t.Fatalf("last = %q, want zeta", got[2].ModID)
	}
	if in[0].ModID != "zeta" {
		t.Fatal("SortRegistrations must not mutate input")
	}
	empty := ports.SortRegistrations(nil)
	if len(empty) != 0 {
		t.Fatalf("empty sorted len = %d", len(empty))
	}
}
