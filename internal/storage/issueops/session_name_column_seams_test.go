package issueops

import (
	"context"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/steveyegge/beads/internal/storage/sqlbuild"
	"github.com/steveyegge/beads/internal/types"
)

// Every seam that compiles a metadata filter to SQL has to ask for the
// gc_session_name column itself (ga-lb4cccm): a seam that does not ask keeps
// scanning every row, and returns the same rows, so only the SQL shows it.
// `bd list` goes through SearchIssuesWithCountsInTx.

const sessionNameValue = "wa-worker-adhoc-000042"

const (
	probeIssuesColumn = "SHOW COLUMNS FROM `issues` LIKE 'gc_session_name'"
	probeWispsColumn  = "SHOW COLUMNS FROM `wisps` LIKE 'gc_session_name'"
	columnLookup      = `gc_session_name = \? AND JSON_UNQUOTE`
)

func sessionNameFields() map[string]string {
	return map[string]string{"session_name": sessionNameValue}
}

func columnPresentRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"Field", "Type", "Null", "Key", "Default", "Extra"}).
		AddRow("gc_session_name", "varchar(255)", "YES", "MUL", nil, "")
}

func oneRow() *sqlmock.Rows { return sqlmock.NewRows([]string{"1"}).AddRow(1) }

func noIDs() *sqlmock.Rows { return sqlmock.NewRows([]string{"id"}) }

func TestSearchIssuesWithCountsInTx_SessionNameUsesIndexedColumn(t *testing.T) {
	t.Parallel()
	_, mock, tx := beginMockTx(t)

	mock.ExpectQuery(`SELECT 1 FROM wisp_dependencies LIMIT 1`).WillReturnRows(oneRow())
	mock.ExpectQuery(probeIssuesColumn).WillReturnRows(columnPresentRows())
	mock.ExpectQuery(`(?s)FROM issues i\s+WHERE ` + columnLookup).WillReturnRows(noIDs())
	mock.ExpectQuery(`SELECT 1 FROM wisps LIMIT 1`).WillReturnRows(oneRow())
	mock.ExpectQuery(probeWispsColumn).WillReturnRows(columnPresentRows())
	mock.ExpectQuery(`(?s)FROM wisps i\s+WHERE ` + columnLookup).WillReturnRows(noIDs())

	if _, err := SearchIssuesWithCountsInTx(context.Background(), tx, "", types.IssueFilter{MetadataFields: sessionNameFields()}); err != nil {
		t.Fatalf("SearchIssuesWithCountsInTx: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestReadyWorkPredicates_SessionNameUsesIndexedColumn(t *testing.T) {
	t.Parallel()
	_, mock, tx := beginMockTx(t)
	mock.ExpectQuery(probeIssuesColumn).WillReturnRows(columnPresentRows())
	mock.ExpectQuery(`is_blocked`).WillReturnRows(noIDs())

	preds, err := buildReadyWorkPredicates(context.Background(), tx,
		types.WorkFilter{IncludeDeferred: true, MetadataFields: sessionNameFields()}, IssuesFilterTables)
	if err != nil {
		t.Fatalf("buildReadyWorkPredicates: %v", err)
	}
	if !strings.Contains(preds.whereSQL, "gc_session_name = ?") {
		t.Fatalf("ready-work WHERE does not use the indexed column: %s", preds.whereSQL)
	}
}

func TestReadyWispIDPage_SessionNameUsesIndexedColumn(t *testing.T) {
	t.Parallel()
	_, mock, tx := beginMockTx(t)
	mock.ExpectQuery(probeWispsColumn).WillReturnRows(columnPresentRows())
	mock.ExpectQuery(`(?s)FROM wisps.*` + columnLookup).WillReturnRows(noIDs())

	if _, err := queryReadyWispIssueIDPage(context.Background(), tx,
		types.IssueFilter{MetadataFields: sessionNameFields()}, false, sqlbuild.ReadyWorkOrder{}, 10, 0); err != nil {
		t.Fatalf("queryReadyWispIssueIDPage: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGroupedCounts_SessionNameUsesIndexedColumn(t *testing.T) {
	t.Parallel()
	filter := types.IssueFilter{MetadataFields: sessionNameFields()}
	counts := func() *sqlmock.Rows { return sqlmock.NewRows([]string{"k", "n"}) }

	t.Run("column", func(t *testing.T) {
		_, mock, tx := beginMockTx(t)
		mock.ExpectQuery(probeIssuesColumn).WillReturnRows(columnPresentRows())
		mock.ExpectQuery(`(?s)FROM issues WHERE ` + columnLookup).WillReturnRows(counts())

		if _, err := countByColumnInTx(context.Background(), tx, filter, "status", IssuesFilterTables); err != nil {
			t.Fatalf("countByColumnInTx: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
	})
	t.Run("label", func(t *testing.T) {
		_, mock, tx := beginMockTx(t)
		mock.ExpectQuery(probeIssuesColumn).WillReturnRows(columnPresentRows())
		mock.ExpectQuery(`(?s)FROM labels.*` + columnLookup).WillReturnRows(counts())
		mock.ExpectQuery(`(?s)` + columnLookup).WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(0))

		if _, err := countByLabelInTx(context.Background(), tx, filter, IssuesFilterTables); err != nil {
			t.Fatalf("countByLabelInTx: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
	})
}

// From v1.4.0 the counted ready page and the ready count render their
// predicates without a transaction, so each caller probes for the column.
func TestReadyCounts_SessionNameUsesIndexedColumn(t *testing.T) {
	t.Parallel()
	filter := types.WorkFilter{IncludeDeferred: true, MetadataFields: sessionNameFields()}
	noFacts := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"wisps", "wispdeps", "stalei", "stalew", "collision"}).
			AddRow(false, false, false, false, false)
	}

	t.Run("count", func(t *testing.T) {
		_, mock, tx := beginMockTx(t)
		mock.ExpectQuery(`EXISTS \(SELECT 1 FROM wisps\)`).WillReturnRows(noFacts())
		mock.ExpectQuery(probeIssuesColumn).WillReturnRows(columnPresentRows())
		mock.ExpectQuery(`(?s)COUNT.*` + columnLookup).WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(0))

		if _, err := CountReadyWorkInTx(context.Background(), tx, filter); err != nil {
			t.Fatalf("CountReadyWorkInTx: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
	})
	t.Run("page", func(t *testing.T) {
		_, mock, tx := beginMockTx(t)
		mock.ExpectQuery(`EXISTS \(SELECT 1 FROM wisps\)`).WillReturnRows(
			sqlmock.NewRows([]string{"wisps", "wispdeps", "stalei", "stalew"}).AddRow(false, false, false, false))
		mock.ExpectQuery(probeIssuesColumn).WillReturnRows(columnPresentRows())
		mock.ExpectQuery(`(?s)` + columnLookup).WillReturnRows(noIDs())

		if _, err := GetReadyWorkWithCountsInTx(context.Background(), tx, filter); err != nil {
			t.Fatalf("GetReadyWorkWithCountsInTx: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
	})
}
