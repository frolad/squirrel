package squirrel_test

import (
	"reflect"
	"testing"

	"github.com/frolad/squirrel"
)

func checkSQL(t *testing.T, query squirrel.Sqlizer, want string, args ...any) {
	t.Helper()
	got, values, err := query.ToSql()
	if err != nil {
		t.Fatal(err)
	}
	if got != want || !reflect.DeepEqual(values, args) {
		t.Fatalf("got %q %v, want %q %v", got, values, want, args)
	}
}

type roleName string

func (roleName) ToSql() (string, []any, error) {
	return "CURRENT_USER()", nil, nil
}

func TestNestedSelect(t *testing.T) {
	ids := squirrel.Select("id").From("active").With("active",
		squirrel.Select("id").From("users").Where(squirrel.Eq{"active": true})).
		SetOp(squirrel.UnionAll, squirrel.Select("id").From("guests").Where("id > ?", 10)).
		OrderByClause("id = ? DESC", 42).Limit(1)
	query := squirrel.Insert("log").Columns("id").
		Select(squirrel.Select("id").FromSelect(ids, "ids").Where("id <> ?", 3))

	checkSQL(t, query, "INSERT INTO log (id) SELECT id FROM "+
		"(WITH active AS (SELECT id FROM users WHERE active = ?) SELECT id FROM active "+
		"UNION ALL SELECT id FROM guests WHERE id > ? ORDER BY id = ? DESC LIMIT 1) "+
		"AS ids WHERE id <> ?", true, 10, 42, 3)
}

func TestNestedSelectErrors(t *testing.T) {
	invalid := squirrel.Select().From("users")
	base := squirrel.Select("id").From("active")
	for name, query := range map[string]squirrel.SelectBuilder{
		"CTE":       base.With("active", invalid),
		"union":     base.SetOp(squirrel.Union, invalid),
		"union all": base.SetOp(squirrel.UnionAll, invalid),
	} {
		if _, _, err := query.ToSql(); err == nil {
			t.Errorf("%s accepted a SELECT without columns", name)
		}
	}
}
