package history_test

import (
	"context"
	"testing"

	"github.com/poonyawat0511/employee-portal/backend/internal/history"
	"github.com/poonyawat0511/employee-portal/backend/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestRecord(t *testing.T) {
	pool := testutil.NewDB(t)
	ctx := context.Background()

	var id string
	require.NoError(t, pool.QueryRow(ctx, `SELECT id FROM employees WHERE code='EMP001'`).Scan(&id))

	tx, err := pool.Begin(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback(ctx) }()
	require.NoError(t, history.Record(ctx, tx, id, "phone", "0812345678", "0999999999"))
	require.NoError(t, history.Record(ctx, tx, id, "photo", nil, "changed"))
	require.NoError(t, tx.Commit(ctx))

	var field, oldV, newV string
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT field, old_value::text, new_value::text FROM profile_changes WHERE employee_id=$1 AND field='phone'`, id).
		Scan(&field, &oldV, &newV))
	require.Equal(t, `"0812345678"`, oldV)
	require.Equal(t, `"0999999999"`, newV)

	var isNull bool
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT old_value = 'null'::jsonb FROM profile_changes WHERE employee_id=$1 AND field='photo'`, id).Scan(&isNull))
	require.True(t, isNull)
}
