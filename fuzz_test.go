package squirrel_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/frolad/squirrel"
)

func FuzzValuesRowBindings(f *testing.F) {
	f.Add("Ada", int64(7), []byte{0, 1})
	f.Add("'??' /* ? */", int64(-1), []byte("?,?)"))
	f.Add("", int64(0), []byte{})
	f.Fuzz(func(t *testing.T, name string, id int64, digest []byte) {
		lookup := squirrel.Select("name").From("users").Where("id = ?", id)
		query := squirrel.ValuesRow(name, digest).Row(lookup, squirrel.Expr("COALESCE(?, '')", name))
		checkSQL(t, query, "VALUES ROW(?,?), ROW((SELECT name FROM users WHERE id = ?),COALESCE(?, ''))", name, digest, id, name)
	})
}

func FuzzSetOperations(f *testing.F) {
	f.Add([]byte{1, 2, 3, 4, 5, 6})
	f.Add([]byte{0, 1})
	f.Add([]byte{2, 7, 3})
	f.Add([]byte{255})
	f.Fuzz(func(t *testing.T, codes []byte) {
		if len(codes) > 32 {
			t.Skip()
		}
		query := squirrel.Select().Column("? AS id", 0)
		want := []any{0}
		valid := true
		for i, code := range codes {
			op := squirrel.SetOperator(code)
			if op < squirrel.Union || op > squirrel.ExceptAll {
				valid = false
			}
			query = query.SetOp(op, squirrel.Select().Column("? AS id", i+1))
			want = append(want, i+1)
		}
		sql, args, err := query.ToSql()
		if !valid {
			if err == nil {
				t.Fatalf("accepted invalid operators %v", codes)
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(sql, "?") != len(want) || !slices.Equal(args, want) {
			t.Fatalf("got %q with arguments %v, want one placeholder per argument in order %v", sql, args, want)
		}
	})
}
