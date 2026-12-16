package squirrel_test

import (
	"strings"
	"testing"

	"github.com/frolad/squirrel"
)

func TestValuesRow(t *testing.T) {
	base := squirrel.ValuesRow(1, "Ada")
	rows := base.Row(2, "Lin").Row(3, squirrel.Expr("UPPER(?)", "mo"))
	checkSQL(t, rows, "VALUES ROW(?,?), ROW(?,?), ROW(?,UPPER(?))", 1, "Ada", 2, "Lin", 3, "mo")
	checkSQL(t, base, "VALUES ROW(?,?)", 1, "Ada")
}

func TestValuesRowWidth(t *testing.T) {
	for name, rows := range map[string]squirrel.ValuesBuilder{
		"empty row": squirrel.ValuesRow(),
		"short row": squirrel.ValuesRow(1, "Ada").Row(2),
		"long row":  squirrel.ValuesRow(1).Row(2, "Lin").Row(3),
	} {
		if _, _, err := rows.ToSql(); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}

func TestValuesRows(t *testing.T) {
	rows := squirrel.ValuesRows(
		squirrel.Tuple2(1, roleName("owner")),
		squirrel.Tuple2(2, roleName("member")),
	)
	checkSQL(t, rows, "VALUES ROW(?,?), ROW(?,?)", 1, roleName("owner"), 2, roleName("member"))

	query := squirrel.Select("id").From("people").With("people(id, role)", rows).
		Where("id > ?", 0)
	checkSQL(t, query, "WITH people(id, role) AS (SELECT * FROM (VALUES ROW(?,?), ROW(?,?)) AS v) "+
		"SELECT id FROM people WHERE id > ?", 1, roleName("owner"), 2, roleName("member"), 0)
}

func TestValuesRowsRequiresRows(t *testing.T) {
	var rows []squirrel.Row2[int, string]
	if _, _, err := squirrel.ValuesRows(rows...).ToSql(); err == nil || !strings.Contains(err.Error(), "at least one row") {
		t.Fatalf("expected an empty VALUES error, got %v", err)
	}
}

func TestValuesRowsWidths(t *testing.T) {
	for _, tc := range []struct {
		width string
		rows  squirrel.Sqlizer
		sql   string
		args  []any
	}{
		{"2", squirrel.ValuesRows(squirrel.Tuple2(1, 2)),
			"VALUES ROW(?,?)", []any{1, 2}},
		{"3", squirrel.ValuesRows(squirrel.Tuple3(1, 2, 3)),
			"VALUES ROW(?,?,?)", []any{1, 2, 3}},
		{"4", squirrel.ValuesRows(squirrel.Tuple4(1, 2, 3, 4)),
			"VALUES ROW(?,?,?,?)", []any{1, 2, 3, 4}},
		{"5", squirrel.ValuesRows(squirrel.Tuple5(1, 2, 3, 4, 5)),
			"VALUES ROW(?,?,?,?,?)", []any{1, 2, 3, 4, 5}},
		{"6", squirrel.ValuesRows(squirrel.Tuple6(1, 2, 3, 4, 5, 6)),
			"VALUES ROW(?,?,?,?,?,?)", []any{1, 2, 3, 4, 5, 6}},
		{"7", squirrel.ValuesRows(squirrel.Tuple7(1, 2, 3, 4, 5, 6, 7)),
			"VALUES ROW(?,?,?,?,?,?,?)", []any{1, 2, 3, 4, 5, 6, 7}},
		{"8", squirrel.ValuesRows(squirrel.Tuple8(1, 2, 3, 4, 5, 6, 7, 8)),
			"VALUES ROW(?,?,?,?,?,?,?,?)", []any{1, 2, 3, 4, 5, 6, 7, 8}},
	} {
		t.Run(tc.width, func(t *testing.T) {
			checkSQL(t, tc.rows, tc.sql, tc.args...)
		})
	}
}

func TestValuesRowsNilPointer(t *testing.T) {
	row := squirrel.Tuple2(1, "Ada")
	for name, rows := range map[string][]*squirrel.Row2[int, string]{
		"first": {nil, &row},
		"later": {&row, nil},
	} {
		t.Run(name, func(t *testing.T) {
			checkNilTuple(t, func() squirrel.Sqlizer {
				return squirrel.ValuesRows(rows...)
			})
		})
	}
}

func TestValuesRowsPointers(t *testing.T) {
	first := squirrel.Tuple2(1, "Ada")
	second := squirrel.Tuple2(2, "Lin")
	checkSQL(t, squirrel.ValuesRows(&first, &second), "VALUES ROW(?,?), ROW(?,?)", 1, "Ada", 2, "Lin")
}

func TestValuesRowsChain(t *testing.T) {
	base := squirrel.ValuesRows(squirrel.Tuple2(1, "Ada"))
	rows := base.Row(squirrel.Tuple2(2, "Lin")).Row(squirrel.Tuple2(3, "Mo"))
	query := squirrel.Select("name").From("people").With("people(id, name)", rows).
		Where("id > ?", 1)
	checkSQL(t, query, "WITH people(id, name) AS (SELECT * FROM (VALUES "+
		"ROW(?,?), ROW(?,?), ROW(?,?)) AS v) SELECT name FROM people WHERE id > ?",
		1, "Ada", 2, "Lin", 3, "Mo", 1)
	checkSQL(t, base, "VALUES ROW(?,?)", 1, "Ada")
}

func TestValuesRowsChainNilPointer(t *testing.T) {
	first := squirrel.Tuple2(1, "Ada")
	checkNilTuple(t, func() squirrel.Sqlizer {
		return squirrel.ValuesRows(&first).Row(nil)
	})
}

func TestValuesRowScalarSubqueries(t *testing.T) {
	first := squirrel.Select("MAX(id)").From("orders").Where("team_id = ?", 3)
	last := squirrel.Select("MIN(id)").From("archive").Where("team_id = ?", 4)
	fields := []any{1, first, "active", &last}
	rows := squirrel.ValuesRow(fields...)
	checkSQL(t, rows, "VALUES ROW(?,(SELECT MAX(id) FROM orders WHERE team_id = ?),?,(SELECT MIN(id) FROM archive WHERE team_id = ?))", 1, 3, "active", 4)
	if _, ok := fields[1].(squirrel.SelectBuilder); !ok || fields[3] != &last {
		t.Fatal("ValuesRow replaced a subquery in the caller's slice")
	}
}
