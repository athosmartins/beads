package issueops

import (
	"context"
	"fmt"

	"github.com/steveyegge/beads/internal/storage/sqlbuild"
	"github.com/steveyegge/beads/internal/types"
)

// ReadyActiveStatusesInTx reads the custom statuses ready work treats like
// open, for ReadyWorkWhereInputs. A filter that does not ask for open gets
// none, without a query.
func ReadyActiveStatusesInTx(ctx context.Context, tx DBTX, filter types.WorkFilter) ([]string, error) {
	if filter.Status != types.StatusOpen {
		return nil, nil
	}
	rows, err := tx.QueryContext(ctx, sqlbuild.ActiveCustomStatusesSQL)
	if err != nil {
		return nil, fmt.Errorf("get ready work: active custom statuses: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("get ready work: active custom statuses: scan: %w", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get ready work: active custom statuses: %w", err)
	}
	return names, nil
}
