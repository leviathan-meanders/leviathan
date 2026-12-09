package ports_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/thulaen/leviathan/modules/mod_shell/ports"
)

func validPlugin() ports.PluginRecord {
	return ports.PluginRecord{
		PluginID:    "trim-lower",
		Kind:        ports.PluginEngine,
		Version:     "1.0.0",
		ArtifactSHA: strings.Repeat("b2", 32),
		Capability:  []string{"hook.register", "fs:own-dir"},
		Hooks:       []string{"corpus.filter.normalize_url"},
		TimeoutMs:   5,
		MemoryMB:    16,
		FaultCount:  0,
		BreakerOpen: false,
		FencingTok:  4,
	}
}

func TestPluginErrorMessage(t *testing.T) {
	t.Parallel()
	if got := ports.ErrInvalidPlugID.Error(); got == "" {
		t.Fatal("PluginError.Error() returned empty string")
	}
}

func TestIsValidPluginIDAndCap(t *testing.T) {
	t.Parallel()
	if !ports.IsValidPluginID("trim-lower_01.v1") {
		t.Fatal("plugin id must be valid")
	}
	for _, id := range []string{"", " ", "UPPER", "bad id", "a..b"} {
		if ports.IsValidPluginID(id) {
			t.Fatalf("plugin id %q must be invalid", id)
		}
	}
	if ports.IsValidPluginID(strings.Repeat("p", 65)) {
		t.Fatal("long plugin id must be invalid")
	}
	if !ports.IsValidCapability("hook.register") {
		t.Fatal("capability must be valid")
	}
	if !ports.IsValidCapability("fs:own-dir") {
		t.Fatal("colon capability must be valid")
	}
	for _, c := range []string{"", "UPPER", "bad cap!", " lead", "trail "} {
		if ports.IsValidCapability(c) {
			t.Fatalf("capability %q must be invalid", c)
		}
	}
	if ports.IsValidCapability(strings.Repeat("c", 65)) {
		t.Fatal("long capability must be invalid")
	}
}

func pluginCaseRunner(t *testing.T) {
	t.Helper()
	cases := []struct {
		name   string
		mutate func(*ports.PluginRecord)
		want   error
	}{
		{"empty_id", func(p *ports.PluginRecord) { p.PluginID = " " },
			ports.ErrEmptyPluginID},
		{"bad_id", func(p *ports.PluginRecord) { p.PluginID = "BAD ID" },
			ports.ErrInvalidPlugID},
		{"bad_kind", func(p *ports.PluginRecord) { p.Kind = "BOGUS" },
			ports.ErrInvalidPlugKnd},
		{"bad_version", func(p *ports.PluginRecord) { p.Version = "" },
			ports.ErrInvalidPlugVr},
		{"bad_digest", func(p *ports.PluginRecord) {
			p.ArtifactSHA = "short"
		}, ports.ErrInvalidPlugDg},
		{"many_caps", func(p *ports.PluginRecord) {
			p.Capability = []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"}
		}, ports.ErrTooManyCaps},
		{"bad_cap", func(p *ports.PluginRecord) {
			p.Capability = []string{"BAD CAP!"}
		}, ports.ErrInvalidCap},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := validPlugin()
			tc.mutate(&p)
			if err := ports.ValidatePlugin(p); !errors.Is(
				err,
				tc.want,
			) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestValidatePlugin(t *testing.T) {
	t.Parallel()
	if err := ports.ValidatePlugin(validPlugin()); err != nil {
		t.Fatalf("valid plugin error = %v", err)
	}
	check := validPlugin()
	check.Kind = ports.PluginClaudeCheck
	if err := ports.ValidatePlugin(check); err != nil {
		t.Fatalf("claude_check error = %v", err)
	}
	pluginCaseRunner(t)
}

func TestValidatePluginSandbox(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		mutate func(*ports.PluginRecord)
		want   error
	}{
		{"many_hooks", func(p *ports.PluginRecord) {
			p.Hooks = []string{
				"a.b", "a.b", "a.b", "a.b", "a.b", "a.b", "a.b", "a.b", "a.b",
			}
		}, ports.ErrTooManyHooks},
		{"bad_hook", func(p *ports.PluginRecord) {
			p.Hooks = []string{"BADHOOK"}
		}, ports.ErrInvalidPlugHk},
		{"bad_timeout", func(p *ports.PluginRecord) { p.TimeoutMs = 6 },
			ports.ErrInvalidPlugTm},
		{"bad_memory", func(p *ports.PluginRecord) { p.MemoryMB = 17 },
			ports.ErrInvalidPlugMm},
		{"bad_faults", func(p *ports.PluginRecord) { p.FaultCount = -1 },
			ports.ErrInvalidFaultCt},
		{"breaker_mismatch", func(p *ports.PluginRecord) {
			p.BreakerOpen = true
			p.FaultCount = 1
		}, ports.ErrInvalidFaultCt},
		{"bad_fence", func(p *ports.PluginRecord) { p.FencingTok = 0 },
			ports.ErrInvalidFaultCt},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := validPlugin()
			tc.mutate(&p)
			if err := ports.ValidatePlugin(p); !errors.Is(
				err,
				tc.want,
			) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestBreakerTrip(t *testing.T) {
	t.Parallel()
	base := validPlugin()
	if ports.IsTripped(base) {
		t.Fatal("fresh plugin must not be tripped")
	}
	second := ports.NextFault(ports.NextFault(base))
	if ports.IsTripped(second) {
		t.Fatal("two faults must not trip")
	}
	third := ports.NextFault(second)
	if !ports.IsTripped(third) {
		t.Fatal("three faults must trip")
	}
	if !third.BreakerOpen {
		t.Fatal("breaker must be open after three faults")
	}
	open := validPlugin()
	open.FaultCount = 5
	open.BreakerOpen = true
	if !ports.IsTripped(open) {
		t.Fatal("open breaker must report tripped")
	}
}
