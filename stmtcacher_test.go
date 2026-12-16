package squirrel

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStmtCachePrepare(t *testing.T) {
	db := &DBStub{}
	sc := NewStmtCache(db)
	query := "SELECT 1"

	sc.Prepare(query)
	assert.Equal(t, query, db.LastPrepareSql)

	sc.Prepare(query)
	assert.Equal(t, 1, db.PrepareCount, "expected 1 Prepare, got %d", db.PrepareCount)

	// clear statement cache
	assert.Nil(t, sc.Clear())

	// should prepare the query again
	sc.Prepare(query)
	assert.Equal(t, 2, db.PrepareCount, "expected 2 Prepare, got %d", db.PrepareCount)
}

func TestStmtCachePrepareErrors(t *testing.T) {
	db := &DBStub{err: StubError}
	cache := NewStmtCache(db)
	const query = "SELECT 1"
	_, err := cache.Exec(query)
	assert.ErrorIs(t, err, StubError)
	_, err = cache.Query(query)
	assert.ErrorIs(t, err, StubError)
	assert.ErrorIs(t, cache.QueryRow(query).Scan(), StubError)
	_, err = cache.ExecContext(t.Context(), query)
	assert.ErrorIs(t, err, StubError)
	_, err = cache.QueryContext(t.Context(), query)
	assert.ErrorIs(t, err, StubError)
	assert.ErrorIs(t, cache.QueryRowContext(t.Context(), query).Scan(), StubError)
}

func TestStmtCacheRetriesFailedPrepare(t *testing.T) {
	db := &DBStub{err: StubError}
	cache := NewStmtCache(db)
	const query = "SELECT 1"
	_, err := cache.Prepare(query)
	assert.ErrorIs(t, err, StubError)
	db.err = nil
	_, err = cache.PrepareContext(t.Context(), query)
	assert.NoError(t, err)
	assert.Equal(t, 2, db.PrepareCount)
}
