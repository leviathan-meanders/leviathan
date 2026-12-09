package ports_test

import (
	"strings"
	"testing"

	"github.com/thulaen/leviathan/modules/mod_corpus/ports"
)

func validDocument() ports.CorpusDocument {
	return ports.CorpusDocument{
		DocID:           "doc-001",
		WorkspaceID:     "ws-001",
		ConnectorID:     "conn-wp-001",
		CmsKind:         ports.CmsWordPress,
		RemoteObjectID:  "12345",
		CanonicalURL:    "https://example.com/posts/hello-world",
		TaxonomyPath:    "news/tech",
		Title:           "Hello World",
		CanonicalHTML:   "<p>Hello</p>",
		PlainText:       "Hello",
		WordCount:       1,
		ContentSHA256:   strings.Repeat("c3", 32),
		RankingEligible: true,
		SyncEpoch:       11,
	}
}

func TestDocErrorMessage(t *testing.T) {
	t.Parallel()
	if got := ports.ErrInvalidCmsKind.Error(); got == "" {
		t.Fatal("DocError.Error() returned empty string")
	}
}

func TestIsHex64(t *testing.T) {
	t.Parallel()
	if !ports.IsHex64(strings.Repeat("c3", 32)) {
		t.Fatal("hex64 must be valid")
	}
	if ports.IsHex64("short") {
		t.Fatal("short digest must be invalid")
	}
	if ports.IsHex64(strings.Repeat("C3", 32)) {
		t.Fatal("upper digest must be invalid")
	}
}

func TestIsValidCmsKind(t *testing.T) {
	t.Parallel()
	if !ports.IsValidCmsKind(ports.CmsWordPress) {
		t.Fatal("wp_rest_v2 must be valid")
	}
	if !ports.IsValidCmsKind(ports.CmsXenForo) {
		t.Fatal("xf_rest_v2 must be valid")
	}
	if ports.IsValidCmsKind("bogus") {
		t.Fatal("bogus kind must be invalid")
	}
}

func TestIsValidCanonicalURL(t *testing.T) {
	t.Parallel()
	good := []string{
		"https://example.com/posts/hello-world",
		"http://example.com/threads/42",
		"/relative/path",
	}
	for _, u := range good {
		if !ports.IsValidCanonicalURL(u) {
			t.Fatalf("url %q must be valid", u)
		}
	}
	bad := []string{
		"",
		" ",
		"javascript:alert(1)",
		"JaVaScRiPt:alert(1)",
		"data:text/html,hi",
		"vbscript:msgbox",
		"file:///etc/passwd",
		"blob:https://example.com/x",
		"ftp://example.com/x",
		strings.Repeat("u", 2049),
	}
	for _, u := range bad {
		if ports.IsValidCanonicalURL(u) {
			t.Fatalf("url %q must be invalid", u)
		}
	}
}

func TestValidateDocument(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateDocument(validDocument()); err != nil {
		t.Fatalf("valid document error = %v", err)
	}
	xf := validDocument()
	xf.CmsKind = ports.CmsXenForo
	xf.CanonicalURL = "/threads/thread-76365-first-post"
	if err := ports.ValidateDocument(xf); err != nil {
		t.Fatalf("xf document error = %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*ports.CorpusDocument)
	}{
		{"empty_refs", func(d *ports.CorpusDocument) { d.DocID = " " }},
		{"bad_kind", func(d *ports.CorpusDocument) { d.CmsKind = "bogus" }},
		{"bad_url", func(d *ports.CorpusDocument) {
			d.CanonicalURL = "javascript:alert(1)"
		}},
		{"long_tax", func(d *ports.CorpusDocument) {
			d.TaxonomyPath = strings.Repeat("t", 513)
		}},
		{"long_title", func(d *ports.CorpusDocument) {
			d.Title = strings.Repeat("t", 513)
		}},
		{"bad_sha", func(d *ports.CorpusDocument) { d.ContentSHA256 = "x" }},
		{"neg_words", func(d *ports.CorpusDocument) { d.WordCount = -1 }},
		{"quarantined", func(d *ports.CorpusDocument) {
			d.RankingEligible = false
		}},
		{"bad_epoch", func(d *ports.CorpusDocument) { d.SyncEpoch = 0 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := validDocument()
			tc.mutate(&d)
			if err := ports.ValidateDocument(d); err == nil {
				t.Fatalf("%s expected error", tc.name)
			}
		})
	}
	big := validDocument()
	big.CanonicalHTML = strings.Repeat("x", 4194305)
	if err := ports.ValidateDocument(big); err == nil {
		t.Fatal("expected oversized html error")
	}
}
