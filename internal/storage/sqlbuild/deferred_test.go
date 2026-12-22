package sqlbuild

import (
	"strings"
	"testing"
)

// Once Dolt 2.8.6 has table statistics it joins these by walking every row of
// the parent table (0.5 s on 74k issues, run several times per bd ready) to
// find a handful of deferred parents. The hint makes it start from them.
func TestDeferredChildrenSQLStartsFromTheDeferredParents(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ depTable, parentTable, targetCol string }{
		{"dependencies", "issues", "depends_on_issue_id"},
		{"dependencies", "wisps", "depends_on_wisp_id"},
		{"wisp_dependencies", "issues", "depends_on_issue_id"},
		{"wisp_dependencies", "wisps", "depends_on_wisp_id"},
	} {
		got := strings.Join(strings.Fields(DeferredChildrenSQL(tc.depTable, tc.parentTable)), " ")
		want := "SELECT /*+ JOIN_ORDER(parent,dep) LOOKUP_JOIN(parent,dep) */ dep.issue_id" +
			" FROM " + tc.depTable + " dep JOIN " + tc.parentTable + " parent ON parent.id = dep." + tc.targetCol +
			" WHERE dep.type = 'parent-child' AND parent.defer_until IS NOT NULL AND parent.defer_until > UTC_TIMESTAMP()"
		if got != want {
			t.Errorf("DeferredChildrenSQL(%s, %s):\n got %s\nwant %s", tc.depTable, tc.parentTable, got, want)
		}
	}
}
