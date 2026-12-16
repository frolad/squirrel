package squirrel_test

import (
	"testing"

	"github.com/frolad/squirrel"
)

func TestSetOp(t *testing.T) {
	stmt := squirrel.StatementBuilder
	a := stmt.Select("id").From("users").Where("id > ?", 3)
	b := stmt.Select("id").From("archive").Where("id < ?", 9)
	for op, sql := range map[squirrel.SetOperator]string{
		squirrel.Union: "UNION", squirrel.UnionAll: "UNION ALL",
		squirrel.Intersect: "INTERSECT", squirrel.IntersectAll: "INTERSECT ALL",
		squirrel.Except: "EXCEPT", squirrel.ExceptAll: "EXCEPT ALL",
	} {
		checkSQL(t, a.SetOp(op, b), "SELECT id FROM users WHERE id > ? "+sql+
			" SELECT id FROM archive WHERE id < ?", 3, 9)
	}
}

func TestInvalidSetOp(t *testing.T) {
	query := squirrel.Select("1").SetOp(0, squirrel.Select("2"))
	if _, _, err := query.ToSql(); err == nil {
		t.Fatal("accepted an unknown set operator")
	}
}

func TestSetOpPrecedence(t *testing.T) {
	a, b, c := squirrel.Select("1"), squirrel.Select("2"), squirrel.Select("3")
	query := a.SetOp(squirrel.Union, b).SetOp(squirrel.Intersect, c)
	checkSQL(t, query, "( SELECT 1 UNION SELECT 2 ) INTERSECT SELECT 3")
	checkSQL(t, a.SetOp(squirrel.Except, b.SetOp(squirrel.IntersectAll, c)),
		"SELECT 1 EXCEPT (SELECT 2 INTERSECT ALL SELECT 3)")
}

func TestUnionPagination(t *testing.T) {
	users := squirrel.Select("id").From("users").Where(squirrel.Eq{"active": true})
	archived := squirrel.Select("id").From("archive").Where("id > ?", 9)
	combined := users.SetOp(squirrel.Union, archived).SetOp(squirrel.UnionAll, squirrel.Select("id").From("guests"))

	checkSQL(t, combined.Limit(10).OrderBy("id").Offset(2),
		"SELECT id FROM users WHERE active = ? UNION SELECT id FROM archive WHERE id > ? "+
			"UNION ALL SELECT id FROM guests ORDER BY id LIMIT 10 OFFSET 2", true, 9)
	checkSQL(t, users, "SELECT id FROM users WHERE active = ?", true)
}

func TestUnionOperandScope(t *testing.T) {
	first := squirrel.Select("id").From("users").OrderBy("id").Limit(1)
	second := squirrel.Select("id").From("archive").SetOp(squirrel.Union, squirrel.Select("id").From("guests")).Limit(2)
	query := first.SetOp(squirrel.UnionAll, second).OrderBy("id DESC").Limit(3)
	checkSQL(t, query, "( SELECT id FROM users ORDER BY id LIMIT 1 ) UNION ALL "+
		"(SELECT id FROM archive UNION SELECT id FROM guests LIMIT 2) ORDER BY id DESC LIMIT 3")
}
