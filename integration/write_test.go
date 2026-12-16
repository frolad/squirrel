package integration

import (
	"database/sql"
	"testing"

	"github.com/frolad/squirrel"
	"github.com/stretchr/testify/require"
)

func joinedDB(t *testing.T) *sql.DB {
	t.Helper()
	db := testDB(t)
	createTestTable(t, db, "squirrel_matches")
	_, err := db.Exec("INSERT INTO squirrel_matches VALUES (2,'paid'),(3,'void'),(4,'paid')")
	require.NoError(t, err)
	return db
}

func assertContents(t *testing.T, db *sql.DB, table string, want ...string) {
	t.Helper()
	q := squirrel.Select("CONCAT(k, ':', v)").From(table).OrderBy("k").RunWith(db)
	assertVals(t, q, want...)
}

func TestJoinedUpdate(t *testing.T) {
	db := joinedDB(t)
	_, err := squirrel.Update("squirrel_integration AS u").
		Join("squirrel_matches m ON m.k = u.k AND m.v = ?", "paid").
		Set("u.v", "updated").Where("u.k < ?", 4).RunWith(db).ExecContext(t.Context())
	require.NoError(t, err)
	assertContents(t, db, "squirrel_integration", "1:foo", "2:updated", "3:bar", "4:baz")
	assertContents(t, db, "squirrel_matches", "2:paid", "3:void", "4:paid")
}

func TestJoinedDelete(t *testing.T) {
	db := joinedDB(t)
	_, err := squirrel.Delete("squirrel_integration AS u").
		Join("squirrel_matches m ON m.k = u.k AND m.v = ?", "paid").
		Where("u.k < ?", 4).RunWith(db).ExecContext(t.Context())
	require.NoError(t, err)
	assertContents(t, db, "squirrel_integration", "1:foo", "3:bar", "4:baz")
	assertContents(t, db, "squirrel_matches", "2:paid", "3:void", "4:paid")
}

func TestUpsert(t *testing.T) {
	db := testDB(t)
	_, err := squirrel.Insert("squirrel_integration").Columns("k", "v").
		Values(3, "changed").Values(5, "inserted").
		OnDuplicateKeyUpdate("incoming", squirrel.Eq{"v": squirrel.Expr("incoming.v")}).
		RunWith(db).ExecContext(t.Context())
	require.NoError(t, err)
	assertContents(t, db, "squirrel_integration", "1:foo", "2:foo", "3:changed", "4:baz", "5:inserted")
}
