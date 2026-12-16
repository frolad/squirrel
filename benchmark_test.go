package squirrel_test

import (
	"fmt"
	"testing"

	"github.com/frolad/squirrel"
)

func BenchmarkSelectToSQL(b *testing.B) {
	users := squirrel.Select("id").From("users").Where("team_id = ?", 7)
	archive := squirrel.Select("id").From("archive").Where("team_id = ?", 7)
	combined := users.SetOp(squirrel.UnionAll, archive)
	page := squirrel.Select("id").From("members").With("members", combined).
		Where("id > ?", 42).OrderBy("id").Limit(50)
	for _, tc := range []struct {
		name  string
		query squirrel.SelectBuilder
	}{
		{"simple", users},
		{"cte_union", page},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, _, err := tc.query.ToSql(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkTupleBuilders(b *testing.B) {
	for _, n := range []int{1, 100, 1000} {
		rows := make([]squirrel.Row2[int, string], n)
		for i := range rows {
			rows[i] = squirrel.Tuple2(i, "member")
		}
		b.Run(fmt.Sprintf("TupleIn/%d", n), func(b *testing.B) {
			columns := [2]string{"user_id", "role"}
			b.ReportAllocs()
			for b.Loop() {
				if _, _, err := squirrel.TupleIn(columns, rows...).ToSql(); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(fmt.Sprintf("ValuesRows/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, _, err := squirrel.ValuesRows(rows...).ToSql(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
