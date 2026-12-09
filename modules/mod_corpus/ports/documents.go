// Package ports defines public contracts and immutable DTOs for mod_corpus.
package ports

import (
	"context"
	"fmt"
	"strings"
)

// DocError identifies a deterministic corpus validation failure.
type DocError string

// Error returns the human-readable validation failure message.
func (e DocError) Error() string {
	return string(e)
}

// Deterministic document sentinel errors enforced across mod_corpus.
const (
	ErrEmptyDocRef    DocError = "document refs must not be empty"
	ErrInvalidCmsKind DocError = "cms kind must be wp_rest_v2/xf_rest_v2"
	ErrInvalidDocURL  DocError = "canonical url uses allowlist only"
	ErrInvalidDocSHA  DocError = "content sha256 must be 64 lower hex"
	ErrInvalidWordCt  DocError = "word count must be >= 0"
	ErrQuarantinedDoc DocError = "ranking_eligible must stay true"
	ErrInvalidDocSync DocError = "sync epoch must be positive"
	ErrOversizedHTML  DocError = "canonical html exceeds 4 MB"
)

// Dual-CMS kinds from SPEC-03-CMS-001.
const (
	CmsWordPress string = "wp_rest_v2"
	CmsXenForo   string = "xf_rest_v2"
)

// Corpus bounds from SPEC-03-CMS-005 and SPEC-03-RES-001.
const (
	MaxURLLen    = 2048
	MaxTitleLen  = 512
	MaxHTMLBytes = 4194304
	MaxTaxLen    = 512
)

// CorpusDocument is the immutable normalized WP/XF DTO.
type CorpusDocument struct {
	DocID           string `json:"doc_id"`
	WorkspaceID     string `json:"workspace_id"`
	ConnectorID     string `json:"connector_id"`
	CmsKind         string `json:"cms_kind"`
	RemoteObjectID  string `json:"remote_object_id"`
	CanonicalURL    string `json:"canonical_url"`
	TaxonomyPath    string `json:"taxonomy_path"`
	Title           string `json:"title"`
	CanonicalHTML   string `json:"canonical_html"`
	PlainText       string `json:"plain_text"`
	WordCount       int    `json:"word_count"`
	ContentSHA256   string `json:"content_sha256"`
	RankingEligible bool   `json:"ranking_eligible"`
	SyncEpoch       int64  `json:"sync_epoch"`
}

// CorpusStore persists normalized documents without SQL leakage.
type CorpusStore interface {
	Upsert(ctx context.Context, doc CorpusDocument) error
	Load(ctx context.Context, docID string) (CorpusDocument, error)
}

// IsHex64 reports 64 lower-case hex digest shape.
func IsHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, r := range s {
		isDigit := r >= '0' && r <= '9'
		isHex := r >= 'a' && r <= 'f'
		if !(isDigit || isHex) {
			return false
		}
	}
	return true
}

// IsValidCmsKind reports the two allowlisted connector kinds.
func IsValidCmsKind(k string) bool {
	return k == CmsWordPress || k == CmsXenForo
}

// IsValidCanonicalURL reports allowlist http/https/relative URLs.
func IsValidCanonicalURL(u string) bool {
	if len(u) == 0 || len(u) > MaxURLLen {
		return false
	}
	if strings.TrimSpace(u) != u {
		return false
	}
	lower := strings.ToLower(u)
	for _, bad := range []string{
		"javascript:",
		"vbscript:",
		"data:",
		"file:",
		"blob:",
	} {
		if strings.Contains(lower, bad) {
			return false
		}
	}
	if strings.HasPrefix(u, "/") {
		return true
	}
	return strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "https://")
}

// ValidateDocument enforces equal-eligibility and allowlist bounds.
func ValidateDocument(d CorpusDocument) error {
	if strings.TrimSpace(d.DocID) == "" ||
		strings.TrimSpace(d.WorkspaceID) == "" ||
		strings.TrimSpace(d.ConnectorID) == "" ||
		strings.TrimSpace(d.RemoteObjectID) == "" {
		return fmt.Errorf("refs: %w", ErrEmptyDocRef)
	}
	if !IsValidCmsKind(d.CmsKind) {
		return fmt.Errorf("cms %q: %w", d.CmsKind, ErrInvalidCmsKind)
	}
	if !IsValidCanonicalURL(d.CanonicalURL) {
		return fmt.Errorf("url: %w", ErrInvalidDocURL)
	}
	if len(d.TaxonomyPath) > MaxTaxLen {
		return fmt.Errorf("taxonomy: %w", ErrInvalidDocURL)
	}
	if len(d.Title) > MaxTitleLen {
		return fmt.Errorf("title: %w", ErrInvalidDocURL)
	}
	if len(d.CanonicalHTML) > MaxHTMLBytes {
		return fmt.Errorf("html: %w", ErrOversizedHTML)
	}
	if !IsHex64(d.ContentSHA256) {
		return fmt.Errorf("sha: %w", ErrInvalidDocSHA)
	}
	if d.WordCount < 0 {
		return fmt.Errorf("words: %w", ErrInvalidWordCt)
	}
	if !d.RankingEligible {
		return fmt.Errorf("eligible: %w", ErrQuarantinedDoc)
	}
	if d.SyncEpoch <= 0 {
		return fmt.Errorf("epoch: %w", ErrInvalidDocSync)
	}
	return nil
}
