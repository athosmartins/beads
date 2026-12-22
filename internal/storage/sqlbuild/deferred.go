package sqlbuild

import "fmt"

// DeferredChildrenSQL selects the children, recorded in depTable, of parents in
// parentTable whose defer_until is still in the future. Both names are fixed
// table names, never user input.
//
// The join hint starts from the deferred parents. Without it, once Dolt has
// table statistics it walks every row of parentTable to find them.
func DeferredChildrenSQL(depTable, parentTable string) string {
	targetCol := "depends_on_issue_id"
	if parentTable == "wisps" {
		targetCol = "depends_on_wisp_id"
	}
	//nolint:gosec // G201: depTable and parentTable are hardcoded by every caller.
	return fmt.Sprintf(`
		SELECT /*+ JOIN_ORDER(parent,dep) LOOKUP_JOIN(parent,dep) */ dep.issue_id
		FROM %s dep
		JOIN %s parent ON parent.id = dep.%s
		WHERE dep.type = 'parent-child'
		  AND parent.defer_until IS NOT NULL
		  AND parent.defer_until > UTC_TIMESTAMP()
	`, depTable, parentTable, targetCol)
}
