package ports_test

import (
	"math"
	"strings"
	"testing"

	"github.com/thulaen/leviathan/modules/mod_gate/ports"
)

func validRule() ports.RuleDescriptor {
	return ports.RuleDescriptor{
		RuleID:      "R001",
		FamilyCode:  "FAM-01",
		Version:     1,
		ParamsJSON:  "{}",
		SafetyFloor: "{}",
		Enabled:     true,
		Severity:    ports.SevHard,
		Remediation: "Fix it",
		TooltipEn:   "What it means",
	}
}

func validEval() ports.Evaluation {
	return ports.Evaluation{
		EvalID:         "eval-001",
		WorkspaceID:    "ws-001",
		TargetDocID:    "doc-001",
		DraftSHA256:    strings.Repeat("f6", 32),
		ContentRankSc:  82.5,
		AllGatesPassed: true,
	}
}

func validVerdict() ports.CheckVerdict {
	return ports.CheckVerdict{
		EvalID:        "eval-001",
		RuleID:        "R001",
		Passed:        true,
		MeasuredValue: 0.42,
		PlainFixEn:    "Add one source",
	}
}

func validExport() ports.DualExport {
	return ports.DualExport{
		EvalID:        "eval-001",
		WordSpanLen:   48,
		SPOScore:      0.9,
		NLIEntail:     0.8,
		SquadConf:     0.7,
		GlinerCov:     0.6,
		CanonicalHTML: "<p>Hi</p>",
		WordPressHTML: "<p>Hi</p>",
		XenForoBBCode: "[p]Hi[/p]",
	}
}

func TestGateErrorMessage(t *testing.T) {
	t.Parallel()
	if got := ports.ErrInvalidFamily.Error(); got == "" {
		t.Fatal("GateError.Error() returned empty string")
	}
}

func TestIsValidFamilySeverity(t *testing.T) {
	t.Parallel()
	if !ports.IsValidFamily("FAM-01") {
		t.Fatal("FAM-01 must be valid")
	}
	if !ports.IsValidFamily("FAM-12") {
		t.Fatal("FAM-12 must be valid")
	}
	badFam := []string{
		"", "FAM-00", "FAM-13", "FAM-1",
		"fam-01", "FAM-010", "FAM-0X", "XAM-01",
	}
	for _, f := range badFam {
		if ports.IsValidFamily(f) {
			t.Fatalf("family %q must be invalid", f)
		}
	}
	if !ports.IsValidSeverity(ports.SevHard) {
		t.Fatal("HARD_GATE must be valid")
	}
	if !ports.IsValidSeverity(ports.SevScored) {
		t.Fatal("SCORED_SIGNAL must be valid")
	}
	if ports.IsValidSeverity("BOGUS") {
		t.Fatal("bogus severity must be invalid")
	}
}

func TestIsValidRuleHex(t *testing.T) {
	if !ports.IsValidRuleID("R001") {
		t.Fatal("R001 must be valid")
	}
	if !ports.IsValidRuleID("R108") {
		t.Fatal("R108 must be valid")
	}
	if !ports.IsValidRuleID("MOD_LEARN_TUNE") {
		t.Fatal("MOD id must be valid")
	}
	badIDs := []string{
		"", "R000", "R109", "R12", "R0X1",
		"RX01", "R01X", "MOD_BAD!", "MOD_A..B",
		"mod_learn_tune",
	}
	for _, id := range badIDs {
		if ports.IsValidRuleID(id) {
			t.Fatalf("rule %q must be invalid", id)
		}
	}
	if ports.IsValidRuleID("MOD_ONLY") {
		t.Fatal("short MOD must be invalid")
	}
	if ports.IsValidRuleID(strings.Repeat("R", 65)) {
		t.Fatal("long rule must be invalid")
	}
	if ports.IsHex64(strings.Repeat("f6", 32)) != true {
		t.Fatal("hex64 must be valid")
	}
	if ports.IsHex64("short") {
		t.Fatal("short hex must be invalid")
	}
	if ports.IsHex64(strings.Repeat("F6", 32)) {
		t.Fatal("upper hex must be invalid")
	}
	if ports.IsHex64(strings.Repeat("g6", 32)) {
		t.Fatal("non-hex must be invalid")
	}
}

func TestValidateRule(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateRule(validRule()); err != nil {
		t.Fatalf("valid rule error = %v", err)
	}
	mod := validRule()
	mod.RuleID = "MOD_GATE_CUSTOM"
	mod.Severity = ports.SevScored
	if err := ports.ValidateRule(mod); err != nil {
		t.Fatalf("mod rule error = %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*ports.RuleDescriptor)
	}{
		{"empty_id", func(r *ports.RuleDescriptor) { r.RuleID = " " }},
		{"bad_id", func(r *ports.RuleDescriptor) { r.RuleID = "R999" }},
		{"bad_family", func(r *ports.RuleDescriptor) { r.FamilyCode = "X" }},
		{"bad_sev", func(r *ports.RuleDescriptor) { r.Severity = "X" }},
		{"bad_ver", func(r *ports.RuleDescriptor) { r.Version = 0 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := validRule()
			tc.mutate(&r)
			if err := ports.ValidateRule(r); err == nil {
				t.Fatalf("%s expected error", tc.name)
			}
		})
	}
}

func TestValidateEvaluationAndVerdict(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateEvaluation(validEval()); err != nil {
		t.Fatalf("valid eval error = %v", err)
	}
	bad := validEval()
	bad.EvalID = ""
	if err := ports.ValidateEvaluation(bad); err == nil {
		t.Fatal("expected empty refs error")
	}
	bad = validEval()
	bad.DraftSHA256 = "short"
	if err := ports.ValidateEvaluation(bad); err == nil {
		t.Fatal("expected bad digest error")
	}
	bad = validEval()
	bad.ContentRankSc = 101
	if err := ports.ValidateEvaluation(bad); err == nil {
		t.Fatal("expected bad score error")
	}
	bad = validEval()
	bad.ContentRankSc = math.NaN()
	if err := ports.ValidateEvaluation(bad); err == nil {
		t.Fatal("expected NaN score error")
	}
	if err := ports.ValidateVerdict(validVerdict()); err != nil {
		t.Fatalf("valid verdict error = %v", err)
	}
	badV := validVerdict()
	badV.EvalID = ""
	if err := ports.ValidateVerdict(badV); err == nil {
		t.Fatal("expected empty eval error")
	}
	badV = validVerdict()
	badV.RuleID = "R999"
	if err := ports.ValidateVerdict(badV); err == nil {
		t.Fatal("expected bad rule error")
	}
	badV = validVerdict()
	badV.MeasuredValue = math.Inf(1)
	if err := ports.ValidateVerdict(badV); err == nil {
		t.Fatal("expected bad measure error")
	}
	badV = validVerdict()
	badV.PlainFixEn = ""
	if err := ports.ValidateVerdict(badV); err == nil {
		t.Fatal("expected empty fix error")
	}
}

func TestValidateDualExport(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateDualExport(validExport()); err != nil {
		t.Fatalf("valid export error = %v", err)
	}
	bad := validExport()
	bad.EvalID = ""
	if err := ports.ValidateDualExport(bad); err == nil {
		t.Fatal("expected empty eval error")
	}
	bad = validExport()
	bad.WordSpanLen = -1
	if err := ports.ValidateDualExport(bad); err == nil {
		t.Fatal("expected bad span error")
	}
	bad = validExport()
	bad.SPOScore = 1.5
	if err := ports.ValidateDualExport(bad); err == nil {
		t.Fatal("expected bad prob error")
	}
	bad = validExport()
	bad.GlinerCov = math.NaN()
	if err := ports.ValidateDualExport(bad); err == nil {
		t.Fatal("expected NaN prob error")
	}
	bad = validExport()
	bad.CanonicalHTML = strings.Repeat("x", 4194305)
	if err := ports.ValidateDualExport(bad); err == nil {
		t.Fatal("expected oversized html error")
	}
}
