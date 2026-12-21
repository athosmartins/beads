package issueops

import (
	"context"

	"github.com/steveyegge/beads/internal/storage/sqlbuild"
)

// WithSessionNameColumn returns tables with SessionNameColumn set when — and
// only when — fields (a filter's MetadataFields) looks up the session_name key
// AND the database behind tx has the indexed column on tables.Main
// (ga-lb4cccm). Every seam that compiles a metadata filter to SQL has to call it
// with the tables it is about to hand to the builder: a seam that does not
// returns the same rows, only by scanning all of them.
//
// The lookup is decided per call, never cached: SHOW COLUMNS costs ~2 ms
// (INFORMATION_SCHEMA ~45 ms, measured on Dolt 2.3.1), it only runs for
// session_name lookups that would otherwise scan every row for seconds, and a
// cache would have to be invalidated by the very ops DDL that adds or drops the
// column.
func WithSessionNameColumn(ctx context.Context, tx DBTX, fields map[string]string, tables FilterTables) FilterTables {
	if _, ok := fields[sqlbuild.SessionNameMetadataKey]; !ok {
		return tables
	}
	tables.SessionNameColumn = sessionNameColumnPresent(ctx, tx, tables.Main)
	return tables
}

// sessionNameColumnPresent reports whether table has the gc_session_name column.
//
// vazio → no such column, false (JSON lookup, same rows, just slow);
// falhou/ilegível → any error (SHOW COLUMNS unsupported on the backend, table
// missing, connection trouble) is also false: "could not tell" must land in
// the inert state, because the JSON lookup is always correct and a column
// predicate against a column that is not there is a hard SQL error.
func sessionNameColumnPresent(ctx context.Context, tx DBTX, table string) bool {
	if table != "issues" && table != "wisps" {
		return false
	}
	//nolint:gosec // G202: table is checked against the two literals above
	rows, err := tx.QueryContext(ctx, "SHOW COLUMNS FROM `"+table+"` LIKE '"+sqlbuild.SessionNameColumnName+"'")
	if err != nil {
		return false
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return false
	}
	return rows.Err() == nil
}
