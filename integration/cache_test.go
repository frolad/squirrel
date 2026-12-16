package integration

import (
	"database/sql"
	"testing"

	"github.com/frolad/squirrel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testCache(t *testing.T, db *sql.DB) *squirrel.StmtCache {
	t.Helper()
	cache := squirrel.NewStmtCache(db)
	t.Cleanup(func() { assert.NoError(t, cache.Clear()) })
	return cache
}

func TestCacheExecution(t *testing.T) {
	db := testDB(t)
	cache := testCache(t, db)
	update := squirrel.Update("squirrel_integration").RunWith(cache)
	_, err := update.Set("v", "first").Where("k = ?", 1).Exec()
	require.NoError(t, err)
	_, err = update.Set("v", "second").Where("k = ?", 2).ExecContext(t.Context())
	require.NoError(t, err)

	rows := squirrel.Select("v").From("squirrel_integration").RunWith(cache)
	var value string
	require.NoError(t, rows.Where("k = ?", 1).Scan(&value))
	assert.Equal(t, "first", value)
	require.NoError(t, rows.Where("k = ?", 2).ScanContext(t.Context(), &value))
	assert.Equal(t, "second", value)
	assertVals(t, rows.OrderBy("k"), "first", "second", "bar", "baz")
}

func TestCacheClear(t *testing.T) {
	cache := testCache(t, testDB(t))
	const query = "SELECT v FROM squirrel_integration WHERE k = ?"
	first, err := cache.Prepare(query)
	require.NoError(t, err)
	again, err := cache.PrepareContext(t.Context(), query)
	require.NoError(t, err)
	require.Same(t, first, again)
	require.NoError(t, cache.Clear())
	var value string
	require.Error(t, first.QueryRow(1).Scan(&value))
	next, err := cache.Prepare(query)
	require.NoError(t, err)
	require.NotSame(t, first, next)
	require.NoError(t, next.QueryRow(3).Scan(&value))
	assert.Equal(t, "bar", value)
}

func TestCacheAfterExecError(t *testing.T) {
	db := testDB(t)
	cache := testCache(t, db)
	insert := squirrel.Insert("squirrel_integration").Columns("k", "v").RunWith(cache)
	_, err := insert.Values(1, "duplicate").Exec()
	require.Error(t, err)
	_, err = insert.Values(5, "new").Exec()
	require.NoError(t, err)
	assertContents(t, db, "squirrel_integration", "1:foo", "2:foo", "3:bar", "4:baz", "5:new")
}
