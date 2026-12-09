package ports_test

import (
	"strings"
	"testing"

	"github.com/thulaen/leviathan/modules/mod_telemetry/ports"
)

func validSearch() ports.SearchRow {
	return ports.SearchRow{
		WorkspaceID:    "ws-001",
		ConnectorID:    "conn-gsc-001",
		AccountRef:     "acct-001",
		SourceKind:     ports.SourceGSC,
		ProviderKind:   ports.ProvDirect,
		PrecedenceRank: 0,
		ProviderGen:    2,
		SyncEpoch:      9,
		MetricDate:     "2026-12-01",
		URLHash:        strings.Repeat("d4", 32),
		QueryNorm:      "levis jeans",
		Impressions:    120,
		Clicks:         12,
		CTR:            0.1,
		AvgPosition:    8.3,
	}
}

func validEngage() ports.EngageRow {
	return ports.EngageRow{
		WorkspaceID:    "ws-001",
		ConnectorID:    "conn-ga4-001",
		AccountRef:     "acct-001",
		ProviderKind:   ports.ProvWindsor,
		PrecedenceRank: 1,
		ProviderGen:    3,
		SyncEpoch:      9,
		MetricDate:     "2026-12-01",
		URLHash:        strings.Repeat("e5", 32),
		EngagedSession: 40,
		AvgDwellSec:    95.5,
		Conversions:    2,
	}
}

func validCursor() ports.SyncCursor {
	return ports.SyncCursor{
		ConnectorID:  "conn-gsc-001",
		StreamKey:    "gsc:acct-001:search",
		Datasource:   "google_search_console",
		AccountRef:   "acct-001",
		WatermarkDay: "2026-12-01",
		CursorToken:  "tok-001",
		FencingToken: 5,
	}
}

func TestTelErrorMessage(t *testing.T) {
	t.Parallel()
	if got := ports.ErrInvalidSource.Error(); got == "" {
		t.Fatal("TelError.Error() returned empty string")
	}
}

func TestIsHex64AndDate(t *testing.T) {
	t.Parallel()
	if !ports.IsHex64(strings.Repeat("d4", 32)) {
		t.Fatal("hex64 must be valid")
	}
	if ports.IsHex64("short") {
		t.Fatal("short hash must be invalid")
	}
	if ports.IsHex64(strings.Repeat("C3", 32)) {
		t.Fatal("upper hash must be invalid")
	}
	if !ports.IsValidDate("2026-12-01") {
		t.Fatal("date must be valid")
	}
	for _, d := range []string{"", "2026/12/01", "2026-13-0x", "20261201"} {
		if ports.IsValidDate(d) {
			t.Fatalf("date %q must be invalid", d)
		}
	}
	if !ports.IsValidSource(ports.SourceGSC) {
		t.Fatal("GSC must be valid")
	}
	if !ports.IsValidSource(ports.SourceBing) {
		t.Fatal("BING must be valid")
	}
	if !ports.IsValidSource(ports.SourceGA4) {
		t.Fatal("GA4 must be valid")
	}
	if ports.IsValidSource("BOGUS") {
		t.Fatal("bogus source must be invalid")
	}
	if !ports.IsValidProvider(ports.ProvDirect) {
		t.Fatal("DIRECT must be valid")
	}
	if !ports.IsValidProvider(ports.ProvWindsor) {
		t.Fatal("WINDSOR must be valid")
	}
	if ports.IsValidProvider("BOGUS") {
		t.Fatal("bogus provider must be invalid")
	}
}

func TestValidateSearch(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateSearch(validSearch()); err != nil {
		t.Fatalf("valid search error = %v", err)
	}
	bing := validSearch()
	bing.SourceKind = ports.SourceBing
	if err := ports.ValidateSearch(bing); err != nil {
		t.Fatalf("bing search error = %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*ports.SearchRow)
	}{
		{"empty_refs", func(r *ports.SearchRow) { r.WorkspaceID = " " }},
		{"bad_rank", func(r *ports.SearchRow) { r.PrecedenceRank = -1 }},
		{"bad_gen", func(r *ports.SearchRow) { r.ProviderGen = 0 }},
		{"bad_epoch", func(r *ports.SearchRow) { r.SyncEpoch = 0 }},
		{"bad_source", func(r *ports.SearchRow) { r.SourceKind = "GA4" }},
		{"bad_prov", func(r *ports.SearchRow) { r.ProviderKind = "X" }},
		{"long_acct", func(r *ports.SearchRow) {
			r.AccountRef = strings.Repeat("a", 129)
		}},
		{"bad_date", func(r *ports.SearchRow) { r.MetricDate = "bad" }},
		{"bad_hash", func(r *ports.SearchRow) { r.URLHash = "x" }},
		{"empty_q", func(r *ports.SearchRow) { r.QueryNorm = "" }},
		{"bad_clicks", func(r *ports.SearchRow) { r.Clicks = 200 }},
		{"bad_ctr", func(r *ports.SearchRow) { r.CTR = 1.5 }},
		{"bad_pos", func(r *ports.SearchRow) { r.AvgPosition = -1 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := validSearch()
			tc.mutate(&r)
			if err := ports.ValidateSearch(r); err == nil {
				t.Fatalf("%s expected error", tc.name)
			}
		})
	}
}

func TestValidateEngage(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateEngage(validEngage()); err != nil {
		t.Fatalf("valid engage error = %v", err)
	}
	er := validEngage()
	er.WorkspaceID = ""
	if err := ports.ValidateEngage(er); err == nil {
		t.Fatal("expected empty refs error")
	}
	er = validEngage()
	er.ProviderKind = "X"
	if err := ports.ValidateEngage(er); err == nil {
		t.Fatal("expected bad provider error")
	}
	er = validEngage()
	er.AccountRef = strings.Repeat("a", 129)
	if err := ports.ValidateEngage(er); err == nil {
		t.Fatal("expected long account error")
	}
	er = validEngage()
	er.MetricDate = "bad"
	if err := ports.ValidateEngage(er); err == nil {
		t.Fatal("expected bad date error")
	}
	er = validEngage()
	er.URLHash = "x"
	if err := ports.ValidateEngage(er); err == nil {
		t.Fatal("expected bad hash error")
	}
	er = validEngage()
	er.EngagedSession = -1
	if err := ports.ValidateEngage(er); err == nil {
		t.Fatal("expected bad sessions error")
	}
	er = validEngage()
	er.AvgDwellSec = -1
	if err := ports.ValidateEngage(er); err == nil {
		t.Fatal("expected bad dwell error")
	}
	er = validEngage()
	er.Conversions = -1
	if err := ports.ValidateEngage(er); err == nil {
		t.Fatal("expected bad conversions error")
	}
}

func TestValidateCursor(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateCursor(validCursor()); err != nil {
		t.Fatalf("valid cursor error = %v", err)
	}
	cr := validCursor()
	cr.ConnectorID = ""
	if err := ports.ValidateCursor(cr); err == nil {
		t.Fatal("expected empty cursor refs error")
	}
	cr = validCursor()
	cr.StreamKey = strings.Repeat("s", 129)
	if err := ports.ValidateCursor(cr); err == nil {
		t.Fatal("expected long stream error")
	}
	cr = validCursor()
	cr.AccountRef = strings.Repeat("a", 129)
	if err := ports.ValidateCursor(cr); err == nil {
		t.Fatal("expected long account error")
	}
	cr = validCursor()
	cr.WatermarkDay = "bad"
	if err := ports.ValidateCursor(cr); err == nil {
		t.Fatal("expected bad watermark error")
	}
	cr = validCursor()
	cr.CursorToken = strings.Repeat("c", 513)
	if err := ports.ValidateCursor(cr); err == nil {
		t.Fatal("expected long token error")
	}
	cr = validCursor()
	cr.FencingToken = 0
	if err := ports.ValidateCursor(cr); err == nil {
		t.Fatal("expected bad fence error")
	}
}
