package squirrel_test

import (
	"fmt"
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

func TestNestedArgumentOrder(t *testing.T) {
	ids := squirrel.Select("id").From("users").Where("team_id = ?", 1)
	left := squirrel.Select("id").From("members").
		Where("id > ?", 2).OrderByClause("id = ? DESC", 3).Limit(1)
	right := squirrel.Select("id").From("archive").Where("id < ?", 4)
	combined := left.SetOp(squirrel.UnionAll, right).OrderByClause("id = ? DESC", 5).Limit(1)
	query := squirrel.Select("id").Column("? AS origin", "all").With("members", ids).
		FromSelect(combined, "page").Where("id <> ?", 6)
	checkSQL(t, query, "WITH members AS (SELECT id FROM users WHERE team_id = ?) "+
		"SELECT id, ? AS origin FROM (( SELECT id FROM members WHERE id > ? ORDER BY id = ? DESC LIMIT 1 ) "+
		"UNION ALL SELECT id FROM archive WHERE id < ? ORDER BY id = ? DESC LIMIT 1) AS page WHERE id <> ?",
		1, "all", 2, 3, 4, 5, 6)
	checkSQL(t, left, "SELECT id FROM members WHERE id > ? ORDER BY id = ? DESC LIMIT 1", 2, 3)
}

func TestSubqueryErrorsReachOuterStatement(t *testing.T) {
	invalid := squirrel.Select().From("orders")
	_, _, cause := invalid.ToSql()
	if cause == nil {
		t.Fatal("SELECT without columns succeeded")
	}
	base := squirrel.Select("u.id").From("users u")
	for name, query := range map[string]squirrel.Sqlizer{
		"prefix":        base.PrefixExpr(invalid),
		"in":            base.Where(squirrel.In("u.id", invalid)),
		"exists":        base.Where(squirrel.Exists(invalid)),
		"derived":       base.JoinSelect(invalid, "o", "o.user_id = u.id"),
		"lateral":       base.LeftJoinLateral(invalid, "o", "TRUE"),
		"set order":     base.OrderByClause(invalid).SetOp(squirrel.Union, base),
		"values":        squirrel.ValuesRow(1, invalid),
		"insert select": squirrel.Insert("log").Select(invalid),
		"upsert":        squirrel.Insert("log").Values(1).OnDuplicateKeyUpdate("incoming", squirrel.Eq{"n": invalid}),
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := query.ToSql(); err == nil || err.Error() != cause.Error() {
				t.Fatalf("got %v, want the nested error %v", err, cause)
			}
		})
	}
}

func TestConcurrentBuilderReuse(t *testing.T) {
	members := squirrel.ValuesRows(squirrel.Tuple2(1, "owner"), squirrel.Tuple2(2, "member"))
	base := squirrel.Select("id").With("members(id, role)", members).From("members")
	archive := squirrel.Select("id").From("archive").Where("team_id = ?", 7)
	const prefix = "WITH members(id, role) AS (SELECT * FROM (VALUES ROW(?,?), ROW(?,?)) AS v) SELECT id FROM members"
	for i := range 16 {
		t.Run(fmt.Sprintf("branch_%d", i), func(t *testing.T) {
			t.Parallel()
			branch := base.Where("id > ?", i).SetOp(squirrel.UnionAll, archive).OrderBy("id")
			checkSQL(t, branch, prefix+" WHERE id > ? UNION ALL SELECT id FROM archive WHERE team_id = ? ORDER BY id", 1, "owner", 2, "member", i, 7)
			checkSQL(t, base, prefix, 1, "owner", 2, "member")
		})
	}
}
