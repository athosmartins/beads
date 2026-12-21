package types

import "strings"

// Labels a child never inherits from its parent (ga-y5z6hzh, ga-2svou8).
//
// `bd create --parent` copies the parent's labels onto the new child. Some of
// them classify the work (area:*, lane:*, node:*, framework:*, origem:*) and are
// worth carrying down. The rest record where ONE specific bead stands in a
// process: a gate verdict, a retry counter, a refusal, a delivery status, a
// "done" or "in flight" mark. A child born with those reads as if it had already
// been through the process, so a brand-new slice of a closed parent shows up as
// finished (gate:passed, story:done) or parked (exec:manual, pilot:*) without
// any work having happened, and the dispatcher skips it in silence.
//
// Rule of thumb for adding to the lists: would the label be TRUE of a bead that
// was created one second ago under this parent? If not, it is state.
//
// The match is on the label NAMESPACE (a literal prefix, case-sensitive), not a
// substring: "gates:review", "mygate:x" and a bare "pilot" are unrelated labels
// and keep being inherited.
var nonInheritableLabelPrefixes = []string{
	"gate:",        // gate verdicts and counters: gate:passed, gate:fix-attempt:N, gate:needs-human:*
	"gate-",        // gate memos keyed by sha/run: gate-approved:<sha>, gate-sha-failed:<sha>:*, gate-status:*
	"pilot:",       // dispatcher bookkeeping: no-auto-dispatch, held*, reclaim/refusal counters, refused-reason
	"pool:",        // pool refusals (pool:refused:*)
	"lifecycle:",   // lifecycle flags such as lifecycle:label-conflict
	"delivery:",    // delivery status: delivery:tested, delivery:partial, delivery:failed
	"next-action:", // who owns the next move on THIS bead
	"blocked:",     // blockers of this bead
	"blocked-",     // blocked-on:<id>, blocked-reason:<why>
	"audit:",       // post-merge audit state
	"auto-refino:", // refiner progress on this bead
	"refino:",      // refiner verdicts on this bead
	"refino-gate:", // refino gate claim/verdict: reviewing, escalated, inconsistent-verdict
	"impacto:",     // live-damage mark, backed by evidence about one specific bead
}

// nonInheritableLabels are single labels (not a family) with the same problem.
var nonInheritableLabels = map[string]struct{}{
	"exec:manual":          {}, // "a human runs this one by hand" - about the parent
	"needs-human":          {},
	"needs-human-decision": {},
	"ctx:thin":             {},
	"scope:needs-review":   {},
}

// The story: namespace is the story lifecycle (done, gate, in-flight,
// epic-split, ...). It is blocked as a whole and only these labels, which arm or
// classify the work rather than record progress, may be inherited. A story:
// state added later is therefore NOT inherited until someone lists it here:
// a child missing a label is a one-line fix, a child carrying a stale state
// label vanishes from the dispatcher.
const storyNamespace = "story:"

var inheritableStoryLabels = map[string]struct{}{
	"story:approved":     {},
	"story:unrefined":    {},
	"story:needs-refino": {},
	"story:needs-device": {},
}

// IsInheritableLabel reports whether a label may be copied from a parent onto a
// new child. It governs INHERITANCE only: a label the caller asks for by name is
// never filtered, so `--labels gate:queued` still works.
func IsInheritableLabel(label string) bool {
	if _, blocked := nonInheritableLabels[label]; blocked {
		return false
	}
	if strings.HasPrefix(label, storyNamespace) {
		_, allowed := inheritableStoryLabels[label]
		return allowed
	}
	for _, prefix := range nonInheritableLabelPrefixes {
		if strings.HasPrefix(label, prefix) {
			return false
		}
	}
	return true
}

// FilterInheritableLabels returns the labels that may be inherited, in their
// original order. It never aliases the input; a nil result means none survive.
func FilterInheritableLabels(labels []string) []string {
	var kept []string
	for _, label := range labels {
		if IsInheritableLabel(label) {
			kept = append(kept, label)
		}
	}
	return kept
}
