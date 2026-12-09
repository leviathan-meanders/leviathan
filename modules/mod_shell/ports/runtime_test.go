package ports_test

import (
	"strings"
	"testing"

	"github.com/thulaen/leviathan/modules/mod_shell/ports"
)

func validDownstream() ports.DownstreamFrame {
	return ports.DownstreamFrame{
		V:           1,
		SeqID:       104829,
		TsUnixMs:    1796812200125,
		Topic:       ports.TopicJobsProgress,
		Kind:        ports.KindDelta,
		PayloadJSON: "{}",
	}
}

func validUpstream() ports.UpstreamCommand {
	return ports.UpstreamCommand{
		V:                    1,
		ReqID:                "c7f2a190-4b11-4d8e-9a2b-810293847561",
		Cmd:                  "JOB_PAUSE",
		IdempotencyKey:       "pause-job-91a4-seq-104829",
		ExpectedFencingToken: 14,
		PayloadJSON:          "{}",
	}
}

func validWorkflow() ports.WorkflowEnvelope {
	return ports.WorkflowEnvelope{
		Namespace:      "leviathan",
		WorkflowID:     "sync-wp-001",
		RunID:          "run-001",
		IdempotencyKey: "wf-001-7",
		FencingToken:   7,
		SyncEpoch:      9,
	}
}

func TestBusErrorMessage(t *testing.T) {
	t.Parallel()
	if got := ports.ErrInvalidSubject.Error(); got == "" {
		t.Fatal("BusError.Error() returned empty string")
	}
}

func TestIsValidSubject(t *testing.T) {
	t.Parallel()
	if !ports.IsValidSubject("leviathan.jobs.v1.progress") {
		t.Fatal("subject must be valid")
	}
	invalid := []string{
		"",
		" ",
		"LEVIATHAN.jobs.v1.progress",
		"other.jobs.v1.progress",
		"leviathan.jobs.progress",
		"leviathan.jobs.v1.bad name",
		strings.Repeat("a", 130),
	}
	for _, s := range invalid {
		if ports.IsValidSubject(s) {
			t.Fatalf("subject %q must be invalid", s)
		}
	}
	if err := ports.ValidateSubject("leviathan.jobs.v1.progress"); err != nil {
		t.Fatalf("valid subject error = %v", err)
	}
	if err := ports.ValidateSubject(""); err == nil {
		t.Fatal("expected empty subject error")
	}
	if err := ports.ValidateSubject("bogus"); err == nil {
		t.Fatal("expected bogus subject error")
	}
}

func TestIsValidTopicAndCmd(t *testing.T) {
	t.Parallel()
	topics := []string{
		ports.TopicSystemHealth,
		ports.TopicJobsProgress,
		ports.TopicPercolator,
		ports.TopicCoverage,
		ports.TopicAioTelemetry,
		ports.TopicGraphWatch,
		ports.TopicPluginsModel,
	}
	for _, tp := range topics {
		if !ports.IsValidTopic(tp) {
			t.Fatalf("topic %q must be valid", tp)
		}
	}
	if ports.IsValidTopic("bogus.topic") {
		t.Fatal("bogus topic must be invalid")
	}
	cmds := []string{
		"JOB_PAUSE",
		"JOB_RESUME",
		"PAUSE_ALL",
		"RESUME_ALL",
		"REPAIR_JOB",
		"RESUME_STREAM",
		"SUBSCRIBE_VIEW",
		"UNSUBSCRIBE_VIEW",
		"PRIVACY_MODE_SET",
		"ENGINE_SHUTDOWN",
	}
	for _, c := range cmds {
		if !ports.IsValidSockCmd(c) {
			t.Fatalf("cmd %q must be valid", c)
		}
	}
	if ports.IsValidSockCmd("BOGUS_CMD") {
		t.Fatal("bogus cmd must be invalid")
	}
}

func TestValidateDownstream(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateDownstream(validDownstream()); err != nil {
		t.Fatalf("valid downstream error = %v", err)
	}
	snap := validDownstream()
	snap.Kind = ports.KindSnapshot
	if err := ports.ValidateDownstream(snap); err != nil {
		t.Fatalf("snapshot error = %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*ports.DownstreamFrame)
	}{
		{"bad_v", func(f *ports.DownstreamFrame) { f.V = 2 }},
		{"bad_ts", func(f *ports.DownstreamFrame) { f.TsUnixMs = 0 }},
		{"bad_topic", func(f *ports.DownstreamFrame) {
			f.Topic = "bogus.topic"
		}},
		{"bad_kind", func(f *ports.DownstreamFrame) { f.Kind = "BOGUS" }},
		{"big_payload", func(f *ports.DownstreamFrame) {
			f.PayloadJSON = strings.Repeat("x", 65537)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := validDownstream()
			tc.mutate(&f)
			if err := ports.ValidateDownstream(f); err == nil {
				t.Fatalf("%s expected error", tc.name)
			}
		})
	}
}

func TestValidateUpstream(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateUpstream(validUpstream()); err != nil {
		t.Fatalf("valid upstream error = %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*ports.UpstreamCommand)
	}{
		{"bad_v", func(c *ports.UpstreamCommand) { c.V = 2 }},
		{"empty_req", func(c *ports.UpstreamCommand) { c.ReqID = " " }},
		{"long_req", func(c *ports.UpstreamCommand) {
			c.ReqID = strings.Repeat("r", 65)
		}},
		{"bad_cmd", func(c *ports.UpstreamCommand) { c.Cmd = "BOGUS" }},
		{"empty_key", func(c *ports.UpstreamCommand) {
			c.IdempotencyKey = ""
		}},
		{"bad_fence", func(c *ports.UpstreamCommand) {
			c.ExpectedFencingToken = -1
		}},
		{"big_payload", func(c *ports.UpstreamCommand) {
			c.PayloadJSON = strings.Repeat("x", 65537)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := validUpstream()
			tc.mutate(&c)
			if err := ports.ValidateUpstream(c); err == nil {
				t.Fatalf("%s expected error", tc.name)
			}
		})
	}
}

func TestValidateWorkflow(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateWorkflow(validWorkflow()); err != nil {
		t.Fatalf("valid workflow error = %v", err)
	}
	bad := validWorkflow()
	bad.Namespace = ""
	if err := ports.ValidateWorkflow(bad); err == nil {
		t.Fatal("expected empty namespace error")
	}
	bad = validWorkflow()
	bad.WorkflowID = strings.Repeat("w", 129)
	if err := ports.ValidateWorkflow(bad); err == nil {
		t.Fatal("expected long workflow id error")
	}
	bad = validWorkflow()
	bad.IdempotencyKey = ""
	if err := ports.ValidateWorkflow(bad); err == nil {
		t.Fatal("expected empty key error")
	}
	bad = validWorkflow()
	bad.FencingToken = 0
	if err := ports.ValidateWorkflow(bad); err == nil {
		t.Fatal("expected bad fence error")
	}
	bad = validWorkflow()
	bad.SyncEpoch = 0
	if err := ports.ValidateWorkflow(bad); err == nil {
		t.Fatal("expected bad epoch error")
	}
}

func TestDecideReplay(t *testing.T) {
	t.Parallel()
	if got := ports.DecideReplay(100, 200, true); got != ports.SendSnapshot {
		t.Fatalf("boot change got %q", got)
	}
	if got := ports.DecideReplay(0, 500, false); got != ports.SendSnapshot {
		t.Fatalf("zero last got %q", got)
	}
	if got := ports.DecideReplay(200, 100, false); got != ports.SendSnapshot {
		t.Fatalf("wrap got %q", got)
	}
	if got := ports.DecideReplay(100, 200, false); got != ports.ReplayDeltas {
		t.Fatalf("window got %q", got)
	}
	last := uint64(10)
	sNow := last + ports.RingCapEvents + 1
	if got := ports.DecideReplay(last, sNow, false); got != ports.SendSnapshot {
		t.Fatalf("aged out got %q", got)
	}
	edge := last + ports.RingCapEvents
	if got := ports.DecideReplay(last, edge, false); got != ports.ReplayDeltas {
		t.Fatalf("edge got %q", got)
	}
}
