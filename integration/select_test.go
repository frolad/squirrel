package integration

import (
	"testing"

	"github.com/frolad/squirrel"
)

func TestCTE(t *testing.T) {
	filtered := squirrel.Select("k", "v").From("squirrel_integration").Where("k > ?", 1)
	query := testSelect(t).With("filtered", filtered).From("filtered").Where("k < ?", 4)
	assertVals(t, query, "foo", "bar")
}

func TestRecursiveCTE(t *testing.T) {
	seed := squirrel.Select().Column("CAST(? AS SIGNED) AS n", 1)
	step := squirrel.Select("n+1").From("seq").Where("n < ?", 3)
	query := squirrel.Select("n").WithRecursive("seq(n)", seed.SetOp(squirrel.UnionAll, step)).
		From("seq").OrderBy("n").RunWith(testDB(t))
	assertVals(t, query, "1", "2", "3")
}

func TestSetOperations(t *testing.T) {
	db := testDB(t)
	rows := squirrel.Select("v").From("squirrel_integration")
	// The left side contains bar twice and the right side once. Both contain foo twice.
	left := rows.SetOp(squirrel.UnionAll, rows.Where("k = ?", 3))
	right := rows.Where("k < ?", 4)
	for _, tc := range []struct {
		name string
		op   squirrel.SetOperator
		want []string
	}{
		{"union", squirrel.Union, []string{"bar", "baz", "foo"}},
		{"union all", squirrel.UnionAll, []string{"bar", "bar", "bar", "baz", "foo", "foo", "foo", "foo"}},
		{"intersect", squirrel.Intersect, []string{"bar", "foo"}},
		{"intersect all", squirrel.IntersectAll, []string{"bar", "foo", "foo"}},
		{"except", squirrel.Except, []string{"baz"}},
		{"except all", squirrel.ExceptAll, []string{"bar", "baz"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertVals(t, left.SetOp(tc.op, right).OrderBy("v").RunWith(db), tc.want...)
		})
	}
}

func TestSetOpCallOrder(t *testing.T) {
	rows := squirrel.Select("k").From("squirrel_integration")
	query := rows.Where("k < ?", 3).SetOp(squirrel.Union, rows.Where("k >= ?", 3)).
		SetOp(squirrel.Intersect, rows.Where(squirrel.BetweenValues("k", 2, 3))).
		OrderBy("k").RunWith(testDB(t))
	assertVals(t, query, "2", "3")
}

func TestSetOpPagination(t *testing.T) {
	rows := squirrel.Select("k").From("squirrel_integration")
	first := rows.OrderBy("k").Limit(2)
	last := rows.OrderBy("k DESC").Limit(2)
	query := first.SetOp(squirrel.UnionAll, last).OrderBy("k").Limit(2).Offset(1).RunWith(testDB(t))
	assertVals(t, query, "2", "3")
}

func TestLateralJoin(t *testing.T) {
	next := squirrel.Select("b.k").From("squirrel_integration b").
		Where("b.k > a.k").OrderBy("b.k").Limit(1)
	rows := squirrel.Select("CONCAT(a.k, ':', COALESCE(n.k, 0))").
		From("squirrel_integration a").OrderBy("a.k").RunWith(testDB(t))
	assertVals(t, rows.JoinLateral(next, "n", "n.k <= ?", 3), "1:2", "2:3")
	assertVals(t, rows.LeftJoinLateral(next, "n", "n.k <= ?", 3), "1:2", "2:3", "3:0", "4:0")
}

func TestRollup(t *testing.T) {
	groups := squirrel.Select("v", "COUNT(*) AS n").From("squirrel_integration").GroupBy("v").WithRollup()
	query := squirrel.Select("CONCAT(COALESCE(v, 'total'), ':', n)").FromSelect(groups, "counts").
		OrderBy("v IS NULL", "v").RunWith(testDB(t))
	assertVals(t, query, "bar:1", "baz:1", "foo:2", "total:4")
}

func TestTupleIn(t *testing.T) {
	pairs := squirrel.TupleIn([2]string{"k", "v"}, squirrel.Tuple2(1, "foo"), squirrel.Tuple2(2, "bar"), squirrel.Tuple2(4, "baz"))
	query := squirrel.Select("k").From("squirrel_integration").Where(pairs).OrderBy("k").RunWith(testDB(t))
	assertVals(t, query, "1", "4")
}

func TestValuesCTE(t *testing.T) {
	db := testDB(t)
	typed := squirrel.ValuesRows(squirrel.Tuple2(2, "Lin")).Row(squirrel.Tuple2(1, "Ada"))
	flexible := squirrel.ValuesRow(2, "Lin").Row(1, squirrel.Expr("UPPER(?)", "ada"))
	query := squirrel.Select("name").From("people").OrderBy("id").RunWith(db)
	assertVals(t, query.With("people(id, name)", typed), "Ada", "Lin")
	assertVals(t, query.With("people(id, name)", flexible), "ADA", "Lin")
}
