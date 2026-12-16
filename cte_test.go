package squirrel_test

import (
	"testing"

	"github.com/frolad/squirrel"
)

func TestWith(t *testing.T) {
	users := squirrel.Select("id").From("users").Where(squirrel.Eq{"active": true})
	base := squirrel.Select("id").From("recent").Where("id > ?", 5)
	query := base.With("active", users).
		With("recent", squirrel.Select("id").From("active").Where("id < ?", 20))

	checkSQL(t, query, "WITH active AS (SELECT id FROM users WHERE active = ?), "+
		"recent AS (SELECT id FROM active WHERE id < ?) SELECT id FROM recent WHERE id > ?", true, 20, 5)
	checkSQL(t, base, "SELECT id FROM recent WHERE id > ?", 5)
}

func TestWithRecursive(t *testing.T) {
	stmt := squirrel.StatementBuilder
	seed := stmt.Select().Column("? AS n", 1)
	step := stmt.Select("n + 1").From("seq").Where("n < ?", 10)
	query := stmt.Select("n").From("seq").Where("n > ?", 2).
		With("seed", seed).
		WithRecursive("seq(n)", stmt.Select("n").From("seed").SetOp(squirrel.UnionAll, step))

	checkSQL(t, query, "WITH RECURSIVE seed AS (SELECT ? AS n), "+
		"seq(n) AS (SELECT n FROM seed UNION ALL SELECT n + 1 FROM seq WHERE n < ?) "+
		"SELECT n FROM seq WHERE n > ?", 1, 10, 2)
}

func TestWithWrites(t *testing.T) {
	stmt := squirrel.StatementBuilder
	seed := stmt.Select().Column("? AS n", 1)
	ids := stmt.Select("n").From("seed").SetOp(squirrel.UnionAll,
		stmt.Select("n+1").From("ids").Where("n < ?", 3))
	filter := squirrel.In("id", stmt.Select("n").From("ids"))
	prefix := "WITH RECURSIVE seed AS (SELECT ? AS n), " +
		"ids(n) AS (SELECT n FROM seed UNION ALL SELECT n+1 FROM ids WHERE n < ?) "
	update := stmt.Update("users").With("seed", seed).Set("active", true).
		WithRecursive("ids(n)", ids).Where(filter)
	deletion := stmt.Delete("users").With("seed", seed).Where(filter).
		WithRecursive("ids(n)", ids).Where("active = ?", false)
	checkSQL(t, update, prefix+"UPDATE users SET active = ? WHERE id IN (SELECT n FROM ids)", 1, 3, true)
	checkSQL(t, deletion, prefix+"DELETE FROM users WHERE id IN (SELECT n FROM ids) AND active = ?", 1, 3, false)
}

func TestWithValuesRow(t *testing.T) {
	stmt := squirrel.StatementBuilder
	people := squirrel.ValuesRow(1, "Ada").Row(2, "Lin")
	prefix := "WITH people(id, name) AS (SELECT * FROM (VALUES ROW(?,?), ROW(?,?)) AS v) "
	ids := stmt.Select("id").From("people")
	filter := squirrel.In("id", ids)
	checkSQL(t, ids.With("people(id, name)", people).Where("id > ?", 0),
		prefix+"SELECT id FROM people WHERE id > ?", 1, "Ada", 2, "Lin", 0)
	checkSQL(t, stmt.Update("users").With("people(id, name)", people).Set("active", 2).Where(filter),
		prefix+"UPDATE users SET active = ? WHERE id IN (SELECT id FROM people)", 1, "Ada", 2, "Lin", 2)
	checkSQL(t, stmt.Delete("users").With("people(id, name)", people).Where(filter),
		prefix+"DELETE FROM users WHERE id IN (SELECT id FROM people)", 1, "Ada", 2, "Lin")
}

func TestWithInvalidSource(t *testing.T) {
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("invalid CTE source panicked instead of returning a ToSql error: %v", p)
		}
	}()
	for _, source := range []squirrel.CTESource{
		squirrel.ValuesRow(1, "Ada").Row(2),
		(*squirrel.SelectBuilder)(nil), (*squirrel.ValuesBuilder)(nil), nil,
		(*squirrel.TypedValuesBuilder[[2]string, squirrel.Row2[int, string]])(nil),
	} {
		query := squirrel.Select("*").From("people").With("people", source)
		if _, _, err := query.ToSql(); err == nil {
			t.Error("accepted an invalid CTE source")
		}
	}
}
