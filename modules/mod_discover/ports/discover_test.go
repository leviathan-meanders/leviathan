package ports_test

import (
	"math"
	"strings"
	"testing"

	"github.com/thulaen/leviathan/modules/mod_discover/ports"
)

func validCluster() ports.TopicCluster {
	return ports.TopicCluster{
		ClusterID:   "cl-001",
		WorkspaceID: "ws-001",
		ModelGenID:  3,
		Label:       "levis care guide",
		DocCount:    42,
		Coherence:   0.62,
	}
}

func validArm() ports.BanditArm {
	return ports.BanditArm{
		ArmID:        "arm-001",
		WorkspaceID:  "ws-001",
		PolicyKind:   ports.PolicyLinUCB,
		ContextDim:   12,
		AlphaPost:    0.8,
		BetaPost:     1.2,
		FencingToken: 9,
	}
}

func validOpp() ports.Opportunity {
	return ports.Opportunity{
		OppID:          "opp-001",
		WorkspaceID:    "ws-001",
		ClusterID:      "cl-001",
		QueryNorm:      "how to wash levis",
		ExpectedReward: 0.44,
		Uncertainty:    0.21,
		CannibalMaxSim: 0.71,
		State:          ports.OppCandidate,
		FencingToken:   9,
	}
}

func TestDiscoverErrorMessage(t *testing.T) {
	t.Parallel()
	if got := ports.ErrInvalidPolicy.Error(); got == "" {
		t.Fatal("DiscoverError.Error() returned empty string")
	}
}

func TestIsValidPolicyAndState(t *testing.T) {
	t.Parallel()
	if !ports.IsValidPolicy(ports.PolicyLinUCB) {
		t.Fatal("LINUCB must be valid")
	}
	if !ports.IsValidPolicy(ports.PolicyThompson) {
		t.Fatal("THOMPSON must be valid")
	}
	if ports.IsValidPolicy("BOGUS") {
		t.Fatal("bogus policy must be invalid")
	}
	for _, s := range []string{
		ports.OppCandidate, ports.OppRanked, ports.OppBlocked,
		ports.OppPromoted,
	} {
		if !ports.IsValidOppState(s) {
			t.Fatalf("state %q must be valid", s)
		}
	}
	if ports.IsValidOppState("BOGUS") {
		t.Fatal("bogus state must be invalid")
	}
}

func TestValidateClusterAndMembership(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateCluster(validCluster()); err != nil {
		t.Fatalf("valid cluster error = %v", err)
	}
	bad := validCluster()
	bad.ClusterID = ""
	if err := ports.ValidateCluster(bad); err == nil {
		t.Fatal("expected empty refs error")
	}
	bad = validCluster()
	bad.ClusterID = strings.Repeat("c", 129)
	if err := ports.ValidateCluster(bad); err == nil {
		t.Fatal("expected long id error")
	}
	bad = validCluster()
	bad.Label = ""
	if err := ports.ValidateCluster(bad); err == nil {
		t.Fatal("expected empty label error")
	}
	bad = validCluster()
	bad.DocCount = -1
	if err := ports.ValidateCluster(bad); err == nil {
		t.Fatal("expected negative docs error")
	}
	bad = validCluster()
	bad.Coherence = 1.5
	if err := ports.ValidateCluster(bad); err == nil {
		t.Fatal("expected bad coherence error")
	}
	bad = validCluster()
	bad.Coherence = math.NaN()
	if err := ports.ValidateCluster(bad); err == nil {
		t.Fatal("expected NaN coherence error")
	}
	m := ports.ClusterMembership{
		ClusterID: "cl-001", DocID: "doc-001", Probability: 0.7,
	}
	if err := ports.ValidateMembership(m); err != nil {
		t.Fatalf("valid membership error = %v", err)
	}
	m.DocID = ""
	if err := ports.ValidateMembership(m); err == nil {
		t.Fatal("expected empty refs error")
	}
	m = ports.ClusterMembership{
		ClusterID: "cl-001", DocID: "doc-001", Probability: 1.5,
	}
	if err := ports.ValidateMembership(m); err == nil {
		t.Fatal("expected bad prob error")
	}
	m.Probability = math.Inf(1)
	if err := ports.ValidateMembership(m); err == nil {
		t.Fatal("expected Inf prob error")
	}
}

func TestValidateArm(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateArm(validArm()); err != nil {
		t.Fatalf("valid arm error = %v", err)
	}
	th := validArm()
	th.PolicyKind = ports.PolicyThompson
	if err := ports.ValidateArm(th); err != nil {
		t.Fatalf("thompson error = %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*ports.BanditArm)
	}{
		{"empty_refs", func(a *ports.BanditArm) { a.ArmID = "" }},
		{"bad_policy", func(a *ports.BanditArm) { a.PolicyKind = "X" }},
		{"bad_dim", func(a *ports.BanditArm) { a.ContextDim = 0 }},
		{"bad_alpha", func(a *ports.BanditArm) { a.AlphaPost = 0 }},
		{"nan_beta", func(a *ports.BanditArm) {
			a.BetaPost = math.NaN()
		}},
		{"bad_fence", func(a *ports.BanditArm) { a.FencingToken = 0 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := validArm()
			tc.mutate(&a)
			if err := ports.ValidateArm(a); err == nil {
				t.Fatalf("%s expected error", tc.name)
			}
		})
	}
	inf := validArm()
	inf.AlphaPost = math.Inf(1)
	if err := ports.ValidateArm(inf); err == nil {
		t.Fatal("expected Inf alpha error")
	}
}

func TestValidateOpportunityAndBlocked(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateOpportunity(validOpp()); err != nil {
		t.Fatalf("valid opp error = %v", err)
	}
	if ports.IsBlocked(validOpp()) {
		t.Fatal("low sim candidate must not block")
	}
	hard := validOpp()
	hard.CannibalMaxSim = 0.92
	if !ports.IsBlocked(hard) {
		t.Fatal("0.92 sim must block")
	}
	flagged := validOpp()
	flagged.State = ports.OppBlocked
	if !ports.IsBlocked(flagged) {
		t.Fatal("BLOCKED state must report blocked")
	}
	cases := []struct {
		name   string
		mutate func(*ports.Opportunity)
	}{
		{"empty_refs", func(o *ports.Opportunity) { o.OppID = "" }},
		{"empty_query", func(o *ports.Opportunity) { o.QueryNorm = " " }},
		{"nan_reward", func(o *ports.Opportunity) {
			o.ExpectedReward = math.NaN()
		}},
		{"neg_uncert", func(o *ports.Opportunity) { o.Uncertainty = -1 }},
		{"bad_cannib", func(o *ports.Opportunity) { o.CannibalMaxSim = 1.5 }},
		{"bad_state", func(o *ports.Opportunity) { o.State = "X" }},
		{"bad_fence", func(o *ports.Opportunity) { o.FencingToken = 0 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			o := validOpp()
			tc.mutate(&o)
			if err := ports.ValidateOpportunity(o); err == nil {
				t.Fatalf("%s expected error", tc.name)
			}
		})
	}
	inf := validOpp()
	inf.Uncertainty = math.Inf(1)
	if err := ports.ValidateOpportunity(inf); err == nil {
		t.Fatal("expected Inf uncertainty error")
	}
}
