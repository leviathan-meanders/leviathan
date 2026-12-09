package ports_test

import (
	"math"
	"strings"
	"testing"

	"github.com/thulaen/leviathan/modules/mod_learn/ports"
)

func validFeature() ports.FeatureDescriptor {
	return ports.FeatureDescriptor{
		FeatureKey:    "bm25f_title",
		ExtractorHook: "learn.filter.extract_features",
		MinVal:        0,
		MaxVal:        100,
		Active:        true,
	}
}

func validModel() ports.ScoringModel {
	return ports.ScoringModel{
		ScoringModelID: "model-xgb-001",
		WorkspaceID:    "ws-001",
		EngineKind:     ports.EngineXGB,
		VaultPath:      "models/xgb/champion.bin",
		ArtifactSHA:    strings.Repeat("a7", 32),
		WeightsCRC:     "1a2b3c4d",
		CvNDCG:         0.962,
		IsActive:       true,
		FencingToken:   11,
	}
}

func validTrial() ports.TpeTrial {
	return ports.TpeTrial{
		TrialID:        "trial-001",
		WorkspaceID:    "ws-001",
		SafetyFloorSHA: strings.Repeat("b8", 32),
		Objectives:     []float64{0.962, 0.11},
		ParetoRank:     0,
		Crowding:       1.5,
		IdempotencyKey: "trial-001-11",
		FencingToken:   11,
	}
}

func TestLearnErrorMessage(t *testing.T) {
	t.Parallel()
	if got := ports.ErrInvalidEngine.Error(); got == "" {
		t.Fatal("LearnError.Error() returned empty string")
	}
}

func TestIsHexAndEngineAndPath(t *testing.T) {
	t.Parallel()
	if !ports.IsHex64(strings.Repeat("a7", 32)) {
		t.Fatal("hex64 must be valid")
	}
	if ports.IsHex64("short") {
		t.Fatal("short hex must be invalid")
	}
	if ports.IsHex64(strings.Repeat("A7", 32)) {
		t.Fatal("upper hex must be invalid")
	}
	if ports.IsHex64(strings.Repeat("z7", 32)) {
		t.Fatal("non-hex must be invalid")
	}
	if !ports.IsHex8("1a2b3c4d") {
		t.Fatal("hex8 must be valid")
	}
	for _, s := range []string{"", "short", "1A2B3C4D", "xyz"} {
		if ports.IsHex8(s) && (s == "1A2B3C4D" || len(s) == 8) {
			t.Fatalf("crc %q must be invalid", s)
		}
	}
	if !ports.IsValidEngine(ports.EngineXGB) {
		t.Fatal("XGBOOST_CUDA must be valid")
	}
	if !ports.IsValidEngine(ports.EngineMLP) {
		t.Fatal("RESIDUAL_MLP must be valid")
	}
	if ports.IsValidEngine("BOGUS") {
		t.Fatal("bogus engine must be invalid")
	}
	if !ports.IsValidVaultPath("models/xgb/champion.bin") {
		t.Fatal("vault path must be valid")
	}
	for _, p := range []string{
		"", "../escape", "/abs", "C:\\w", "bad:char",
		" lead", "trail ", "models/bad*char",
		"-lead/model.bin",
	} {
		if ports.IsValidVaultPath(p) {
			t.Fatalf("path %q must be invalid", p)
		}
	}
	if ports.IsValidVaultPath(strings.Repeat("p", 257)) {
		t.Fatal("long path must be invalid")
	}
}

func TestValidateFeatureAndAttribution(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateFeature(validFeature()); err != nil {
		t.Fatalf("valid feature error = %v", err)
	}
	bad := validFeature()
	bad.FeatureKey = ""
	if err := ports.ValidateFeature(bad); err == nil {
		t.Fatal("expected empty refs error")
	}
	bad = validFeature()
	bad.FeatureKey = strings.Repeat("k", 129)
	if err := ports.ValidateFeature(bad); err == nil {
		t.Fatal("expected long key error")
	}
	bad = validFeature()
	bad.MinVal = math.NaN()
	if err := ports.ValidateFeature(bad); err == nil {
		t.Fatal("expected NaN bounds error")
	}
	bad = validFeature()
	bad.MinVal = 10
	bad.MaxVal = 10
	if err := ports.ValidateFeature(bad); err == nil {
		t.Fatal("expected inverted bounds error")
	}
	if err := ports.ValidateAttribution(ports.ShapAttribution{
		EvalID: "eval-001", ScoringModelID: "model-xgb-001", BaseValue: 0.5,
	}); err != nil {
		t.Fatalf("valid attribution error = %v", err)
	}
	if err := ports.ValidateAttribution(ports.ShapAttribution{
		EvalID: "", ScoringModelID: "m", BaseValue: 0,
	}); err == nil {
		t.Fatal("expected empty refs error")
	}
	if err := ports.ValidateAttribution(ports.ShapAttribution{
		EvalID: "e", ScoringModelID: "m", BaseValue: math.Inf(1),
	}); err == nil {
		t.Fatal("expected Inf base error")
	}
}

func TestValidateModel(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateModel(validModel()); err != nil {
		t.Fatalf("valid model error = %v", err)
	}
	mlp := validModel()
	mlp.EngineKind = ports.EngineMLP
	if err := ports.ValidateModel(mlp); err != nil {
		t.Fatalf("mlp model error = %v", err)
	}
	if !ports.MeetsPromotionFloor(validModel()) {
		t.Fatal("0.962 must meet 0.95 floor")
	}
	low := validModel()
	low.CvNDCG = 0.93
	if ports.MeetsPromotionFloor(low) {
		t.Fatal("0.93 must not meet floor")
	}
	cases := []struct {
		name   string
		mutate func(*ports.ScoringModel)
	}{
		{"empty_refs", func(m *ports.ScoringModel) { m.WorkspaceID = "" }},
		{"long_id", func(m *ports.ScoringModel) {
			m.ScoringModelID = strings.Repeat("m", 129)
		}},
		{"bad_engine", func(m *ports.ScoringModel) { m.EngineKind = "X" }},
		{"bad_path", func(m *ports.ScoringModel) { m.VaultPath = "../x" }},
		{"bad_digest", func(m *ports.ScoringModel) { m.ArtifactSHA = "x" }},
		{"bad_crc", func(m *ports.ScoringModel) { m.WeightsCRC = "ZZZZZZZZ" }},
		{"bad_ndcg", func(m *ports.ScoringModel) { m.CvNDCG = 1.5 }},
		{"bad_fence", func(m *ports.ScoringModel) { m.FencingToken = 0 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := validModel()
			tc.mutate(&m)
			if err := ports.ValidateModel(m); err == nil {
				t.Fatalf("%s expected error", tc.name)
			}
		})
	}
	nan := validModel()
	nan.CvNDCG = math.NaN()
	if err := ports.ValidateModel(nan); err == nil {
		t.Fatal("expected NaN ndcg error")
	}
}

func TestValidateTrial(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateTrial(validTrial()); err != nil {
		t.Fatalf("valid trial error = %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*ports.TpeTrial)
	}{
		{"empty_refs", func(x *ports.TpeTrial) { x.TrialID = "" }},
		{"bad_floor", func(x *ports.TpeTrial) { x.SafetyFloorSHA = "x" }},
		{"empty_objs", func(x *ports.TpeTrial) { x.Objectives = nil }},
		{"many_objs", func(x *ports.TpeTrial) {
			x.Objectives = make([]float64, 9)
		}},
		{"nan_obj", func(x *ports.TpeTrial) {
			x.Objectives = []float64{math.NaN()}
		}},
		{"bad_rank", func(x *ports.TpeTrial) { x.ParetoRank = -1 }},
		{"bad_crowd", func(x *ports.TpeTrial) { x.Crowding = -1 }},
		{"empty_key", func(x *ports.TpeTrial) { x.IdempotencyKey = "" }},
		{"bad_fence", func(x *ports.TpeTrial) { x.FencingToken = 0 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			x := validTrial()
			tc.mutate(&x)
			if err := ports.ValidateTrial(x); err == nil {
				t.Fatalf("%s expected error", tc.name)
			}
		})
	}
	inf := validTrial()
	inf.Crowding = math.Inf(1)
	if err := ports.ValidateTrial(inf); err == nil {
		t.Fatal("expected Inf crowding error")
	}
}
