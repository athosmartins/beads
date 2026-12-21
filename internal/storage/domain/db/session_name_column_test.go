package db

import (
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/steveyegge/beads/internal/types"
)

// The domain/db (proxied-server) twin of the issueops seam tests for
// ga-lb4cccm: the two stacks must compile a session_name lookup the same way.

const (
	probeIssuesColumn = "SHOW COLUMNS FROM `issues` LIKE 'gc_session_name'"
	probeWispsColumn  = "SHOW COLUMNS FROM `wisps` LIKE 'gc_session_name'"
	columnLookup      = `gc_session_name = \? AND JSON_UNQUOTE`
)

func sessionNameFilter() types.IssueFilter {
	return types.IssueFilter{MetadataFields: map[string]string{"session_name": "s1"}}
}

func columnPresentRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"Field", "Type", "Null", "Key", "Default", "Extra"}).
		AddRow("gc_session_name", "varchar(255)", "YES", "MUL", nil, "")
}

func idSrcRows() *sqlmock.Rows { return sqlmock.NewRows([]string{"id", "src"}) }

func met(t *testing.T, mock sqlmock.Sqlmock) {
	t.Helper()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestSearchTable_SessionNameUsesIndexedColumn(t *testing.T) {
	t.Parallel()
	mock, repo := newMockRepo(t)
	mock.ExpectQuery(probeIssuesColumn).WillReturnRows(columnPresentRows())
	mock.ExpectQuery(`(?s)FROM issues.*` + columnLookup).WillReturnRows(sqlmock.NewRows([]string{"id"}))

	if _, err := repo.searchTable(t.Context(), "", sessionNameFilter(), issuesFilterTables); err != nil {
		t.Fatalf("searchTable: %v", err)
	}
	met(t, mock)
}

func TestFilterSearchQueryWithCounts_SessionNameUsesIndexedColumn(t *testing.T) {
	t.Parallel()
	mock, repo := newMockRepo(t)
	mock.ExpectQuery(probeIssuesColumn).WillReturnRows(columnPresentRows())
	mock.ExpectQuery(`(?s)FROM issues i\s+WHERE ` + columnLookup).WillReturnRows(sqlmock.NewRows([]string{"id"}))

	if _, err := repo.runFilterSearchQuery(t.Context(), "", sessionNameFilter(), issuesFilterTables, false); err != nil {
		t.Fatalf("runFilterSearchQuery: %v", err)
	}
	met(t, mock)
}

func TestSearchUnionWithCounts_SessionNameUsesIndexedColumnOnBothLegs(t *testing.T) {
	t.Parallel()
	mock, repo := newMockRepo(t)
	one := func() *sqlmock.Rows { return sqlmock.NewRows([]string{"1"}).AddRow(1) }
	mock.ExpectQuery(`SELECT 1 FROM wisp_dependencies LIMIT 1`).WillReturnRows(one())
	mock.ExpectQuery(`SELECT 1 FROM wisps LIMIT 1`).WillReturnRows(one())
	mock.ExpectQuery(probeIssuesColumn).WillReturnRows(columnPresentRows())
	mock.ExpectQuery(probeWispsColumn).WillReturnRows(columnPresentRows())
	mock.ExpectQuery(`(?s)` + columnLookup + `.*UNION ALL.*` + columnLookup).WillReturnRows(idSrcRows())

	if _, err := repo.searchAcrossIssuesAndWispsWithCounts(t.Context(), "", sessionNameFilter()); err != nil {
		t.Fatalf("searchAcrossIssuesAndWispsWithCounts: %v", err)
	}
	met(t, mock)
}

func TestGetDescendants_SessionNameUsesIndexedColumn(t *testing.T) {
	t.Parallel()
	mock, repo := newMockRepo(t)
	filter := sessionNameFilter()
	filter.SkipWisps = true
	mock.ExpectQuery(probeIssuesColumn).WillReturnRows(columnPresentRows())
	mock.ExpectQuery(`SELECT 1 FROM wisp_dependencies LIMIT 1`).
		WillReturnRows(sqlmock.NewRows([]string{"1"}).AddRow(1))
	mock.ExpectQuery(`(?s)` + columnLookup).WillReturnRows(idSrcRows())

	if _, err := repo.GetDescendants(t.Context(), "bd-1", filter); err != nil {
		t.Fatalf("GetDescendants: %v", err)
	}
	met(t, mock)
}

func TestDomainReadyWorkPredicates_SessionNameUsesIndexedColumn(t *testing.T) {
	t.Parallel()
	mock, repo := newMockRepo(t)
	mock.ExpectQuery(`is_blocked = 1`).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectQuery(probeIssuesColumn).WillReturnRows(columnPresentRows())

	preds, err := repo.buildReadyWorkPredicates(t.Context(),
		types.WorkFilter{IncludeDeferred: true, MetadataFields: map[string]string{"session_name": "s1"}}, issuesFilterTables)
	if err != nil {
		t.Fatalf("buildReadyWorkPredicates: %v", err)
	}
	if !strings.Contains(preds.whereSQL, "gc_session_name = ?") {
		t.Fatalf("ready-work WHERE does not use the indexed column: %s", preds.whereSQL)
	}
}
