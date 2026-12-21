package types

import (
	"reflect"
	"testing"
)

func TestIsInheritableLabel(t *testing.T) {
	cases := []struct {
		label string
		want  bool
	}{
		// ga-y5z6hzh: the cycle labels a slice of a CLOSED parent was born with
		// (wa-93uf5c.4/.5, wa-zmxywv.30.1, wa-xmpoab.2.1, ga-2hd02v.3.x).
		{"gate:passed", false},
		{"story:done", false},
		{"story:gate", false},
		{"gate-approved:0123456789abcdef0123456789abcdef01234567", false},
		{"exec:manual", false},
		{"pilot:reclaim-count:1", false},
		{"pilot:no-auto-dispatch", false},
		{"story:epic-split", false},

		// ga-2svou8: a slice of a parent the gate had failed.
		{"gate:failed", false},
		{"gate:fix-attempt:2", false},
		{"gate:needs-fix", false},
		{"gate:needs-human", false},
		{"gate:needs-human:technical", false},
		{"gate-sha-failed:48d62592411a65c77aca2ef29224faa651664593:code", false},
		{"lifecycle:label-conflict", false},
		{"pilot:refused-reason:umbrella-sliced-owned-by-live-crew", false},
		{"story:needs-human", false},

		// The rest of the process-state families the dispatcher keys on.
		{"gate:queued", false},
		{"gate:nonblocking-findings", false},
		{"gate-status:passed", false},
		{"pilot:held-until:1793313976", false},
		{"pool:refused:engine-rebuild-required", false},
		{"delivery:tested", false},
		{"delivery:partial", false},
		{"next-action:mayor", false},
		{"next-action:athos-decide", false},
		{"blocked:engine-window", false},
		{"blocked-on:ga-3azujf", false},
		{"blocked-reason:decision", false},
		{"audit:pending", false},
		{"auto-refino:refining", false},
		{"refino:info-gap", false},
		{"refino-gate:reviewing", false},
		{"refino-gate:escalated", false},
		{"refino-gate:inconsistent-verdict", false},
		{"impacto:dano-ao-vivo", false},
		{"needs-human", false},
		{"needs-human-decision", false},
		{"ctx:thin", false},
		{"scope:needs-review", false},
		{"story:in-flight", false},
		{"story:epic", false},
		{"story:blocked", false},
		{"story:cancelled", false},
		{"story:awaiting-external-merge", false},
		{"story:needs-approval", false},
		{"story:refinement-in-progress", false},
		{"story:refino-review", false},
		{"story:refino-escalado", false},
		// A story: state nobody has listed yet must NOT leak down.
		{"story:some-state-added-next-month", false},

		// Classification: still inherited.
		{"area:infra", true},
		{"lane:small", true},
		{"node:never", true},
		{"framework:engine", true},
		{"scope:advisory", true},
		{"origem:athos", true},
		{"ctx:ready", true},
		{"exec:auto", true},
		{"needs:engine-window", true},
		{"waiting-on:janela-engine", true},
		{"followup:nonblocking", true},
		{"story:approved", true},
		{"story:unrefined", true},
		{"story:needs-refino", true},
		{"story:needs-device", true},

		// Prefix families, not substrings: look-alikes keep being inherited.
		{"gates:review", true},
		{"mygate:failed", true},
		{"Gate:failed", true},
		{"gate", true},
		{"pilot", true},
		{"lifecycle", true},
		{"deliveryx:y", true},
		{"unblocked:yes", true},
		{"stories:x", true},
		{"story", true},
		{"exec:manual-review", true},
		{"", true},
	}
	for _, tc := range cases {
		if got := IsInheritableLabel(tc.label); got != tc.want {
			t.Errorf("IsInheritableLabel(%q) = %v, want %v", tc.label, got, tc.want)
		}
	}
}

func TestFilterInheritableLabels(t *testing.T) {
	in := []string{"lane:small", "gate:passed", "area:infra", "story:done", "exec:manual", "ctx:ready"}
	got := FilterInheritableLabels(in)
	want := []string{"lane:small", "area:infra", "ctx:ready"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FilterInheritableLabels = %v, want %v", got, want)
	}
	if !reflect.DeepEqual(in, []string{"lane:small", "gate:passed", "area:infra", "story:done", "exec:manual", "ctx:ready"}) {
		t.Fatalf("input was mutated: %v", in)
	}

	if got := FilterInheritableLabels([]string{"gate:passed", "story:done"}); got != nil {
		t.Fatalf("all-state input = %v, want nil", got)
	}
	if got := FilterInheritableLabels(nil); got != nil {
		t.Fatalf("nil input = %v, want nil", got)
	}
}
