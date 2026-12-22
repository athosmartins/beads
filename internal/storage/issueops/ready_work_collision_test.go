package issueops

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/steveyegge/beads/internal/types"
)

// Asking whether any ID is in both issues and wisps scans the whole wisps
// table (0.4 s on a store with 19k wisps) when the answer is no. The overlap of
// the two ready sets answers what the ready total needs, over ready rows only.
func TestCountReadyWorkInTxSubtractsOverlapWithoutScanningForCollisions(t *testing.T) {
	t.Parallel()

	noCollisionScan := sqlmock.QueryMatcherFunc(func(_, actual string) error {
		if strings.Contains(actual, "JOIN wisps ON wisps.id = issues.id") {
			return errors.New("ready read scans every wisp for an ID collision")
		}
		return nil
	})
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(noCollisionScan))
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	mock.ExpectBegin()
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin: %v", err)
	}

	mock.ExpectQuery("probe").WillReturnRows(sqlmock.NewRows(
		[]string{"wisps", "wisp_deps", "stale_issues", "stale_wisps", "deferred_issues", "deferred_wisps"}).
		AddRow(true, true, false, false, false, false))
	mock.ExpectQuery("custom statuses").WillReturnRows(sqlmock.NewRows([]string{"name"}))
	mock.ExpectQuery("family counts").WillReturnRows(sqlmock.NewRows([]string{"issues", "wisps"}).AddRow(5, 2))
	mock.ExpectQuery("overlap").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(1))

	got, err := CountReadyWorkInTx(context.Background(), tx, types.WorkFilter{Status: types.StatusOpen})
	if err != nil {
		t.Fatalf("CountReadyWorkInTx: %v", err)
	}
	if got != 6 {
		t.Fatalf("ready total = %d, want 6 (5 issues + 2 wisps - 1 in both)", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}
