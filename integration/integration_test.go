package integration

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"github.com/frolad/squirrel"
	_ "github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testData = `
		INSERT INTO squirrel_integration VALUES
			(1, 'foo'),
			(3, 'bar'),
			(2, 'foo'),
			(4, 'baz')
		`

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("SQUIRREL_TEST_DSN")
	if dsn == "" {
		t.Skip("set SQUIRREL_TEST_DSN to run the MySQL or Dolt integration tests")
	}
	db, err := sql.Open("mysql", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, db.Close()) })

	createTestTable(t, db, "squirrel_integration")
	_, err = db.Exec(testData)
	require.NoError(t, err)
	return db
}

func createTestTable(t *testing.T, db *sql.DB, name string) {
	t.Helper()
	_, err := db.Exec("CREATE TABLE " + name + " (k INT PRIMARY KEY, v TEXT)")
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := db.Exec("DROP TABLE " + name)
		assert.NoError(t, err)
	})
}

func testSelect(t *testing.T) squirrel.SelectBuilder {
	t.Helper()
	return squirrel.StatementBuilder.RunWith(testDB(t)).Select("v").From("squirrel_integration").OrderBy("k")
}

func assertVals(t *testing.T, s squirrel.SelectBuilder, expected ...string) {
	t.Helper()
	rows, err := s.Query()
	require.NoError(t, err)
	defer rows.Close()
	var vals []string
	for rows.Next() {
		var v string
		require.NoError(t, rows.Scan(&v))
		vals = append(vals, v)
	}
	require.NoError(t, rows.Err())
	assert.Equal(t, expected, vals)
}

func TestSimpleSelect(t *testing.T) {
	assertVals(
		t,
		testSelect(t),
		"foo", "foo", "bar", "baz")
}

func TestEq(t *testing.T) {
	s := testSelect(t)
	assertVals(t, s.Where(squirrel.Eq{"k": 4}), "baz")
	assertVals(t, s.Where(squirrel.NotEq{"k": 2}), "foo", "bar", "baz")
	assertVals(t, s.Where(squirrel.Eq{"k": []int{1, 4}}), "foo", "baz")
	assertVals(t, s.Where(squirrel.NotEq{"k": []int{1, 4}}), "foo", "bar")
	assertVals(t, s.Where(squirrel.Eq{"k": nil}))
	assertVals(t, s.Where(squirrel.NotEq{"k": nil}), "foo", "foo", "bar", "baz")
	assertVals(t, s.Where(squirrel.Eq{"k": []int{}}))
	assertVals(t, s.Where(squirrel.NotEq{"k": []int{}}), "foo", "foo", "bar", "baz")
}

func TestIneq(t *testing.T) {
	s := testSelect(t)
	assertVals(t, s.Where(squirrel.Lt{"k": 3}), "foo", "foo")
	assertVals(t, s.Where(squirrel.Gt{"k": 3}), "baz")
}

func TestConj(t *testing.T) {
	s := testSelect(t)
	assertVals(t, s.Where(squirrel.And{squirrel.Gt{"k": 1}, squirrel.Lt{"k": 4}}), "foo", "bar")
	assertVals(t, s.Where(squirrel.Or{squirrel.Gt{"k": 3}, squirrel.Lt{"k": 2}}), "foo", "baz")
}

func TestContext(t *testing.T) {
	s := testSelect(t)
	ctx := context.Background()
	rows, err := s.QueryContext(ctx)
	if assert.NoError(t, err) {
		assert.NoError(t, rows.Close())
	}
}
