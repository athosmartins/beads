package dolt

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/steveyegge/beads/internal/types"
)

// The DoltStore seams that build their own metadata SQL instead of going
// through issueops' search (ga-lb4cccm).
func TestDoltOwnSeams_SessionNameUsesIndexedColumn(t *testing.T) {
	filter := types.IssueFilter{MetadataFields: map[string]string{"session_name": "s1"}}
	column := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"Field", "Type", "Null", "Key", "Default", "Extra"}).
			AddRow("gc_session_name", "varchar(255)", "YES", "MUL", nil, "")
	}
	const lookup = `gc_session_name = \? AND JSON_UNQUOTE`

	cases := []struct {
		name  string
		table string
		tx    bool
		run   func(ctx context.Context, s *DoltStore, tr *doltTransaction) error
	}{
		{"transaction search", "issues", true, func(ctx context.Context, _ *DoltStore, tr *doltTransaction) error {
			_, err := tr.SearchIssues(ctx, "", filter)
			return err
		}},
		{"iter issues", "issues", true, func(ctx context.Context, s *DoltStore, _ *doltTransaction) error {
			it, err := s.IterIssues(ctx, "", filter)
			if err != nil {
				return err
			}
			return it.Close()
		}},
		{"search wisps", "wisps", false, func(ctx context.Context, s *DoltStore, _ *doltTransaction) error {
			_, err := s.searchWisps(ctx, "", filter)
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("sqlmock.New: %v", err)
			}
			defer func() { _ = db.Close() }()

			var tr *doltTransaction
			if tc.name == "transaction search" {
				mock.ExpectBegin()
				tx, err := db.BeginTx(context.Background(), nil)
				if err != nil {
					t.Fatalf("BeginTx: %v", err)
				}
				tr = &doltTransaction{regularTx: tx, ignoredTx: tx}
			} else if tc.tx {
				mock.ExpectBegin()
			}
			mock.ExpectQuery("SHOW COLUMNS FROM `" + tc.table + "` LIKE 'gc_session_name'").WillReturnRows(column())
			mock.ExpectQuery(`(?s)FROM ` + tc.table + `.*` + lookup).WillReturnRows(sqlmock.NewRows([]string{"id"}))

			if err := tc.run(context.Background(), &DoltStore{db: db}, tr); err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
		})
	}
}
