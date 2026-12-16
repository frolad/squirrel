package squirrel_test

import (
	"testing"

	"github.com/frolad/squirrel"
)

func TestOnDuplicateKeyUpdate(t *testing.T) {
	stmt := squirrel.StatementBuilder
	base := stmt.Insert("users").Columns("id", "name").Values(1, "Ada").Values(2, "Lin")
	query := base.OnDuplicateKeyUpdate("incoming", squirrel.Eq{
		"name":       squirrel.Expr("incoming.name"),
		"active":     true,
		"updated_at": squirrel.Expr("NOW()"),
		"team_id":    stmt.Select("id").From("teams").Where("code = ?", "dev"),
	})
	checkSQL(t, query, "INSERT INTO users (id,name) VALUES (?,?),(?,?) AS incoming "+
		"ON DUPLICATE KEY UPDATE active = ?, name = incoming.name, "+
		"team_id = (SELECT id FROM teams WHERE code = ?), updated_at = NOW()", 1, "Ada", 2, "Lin", true, "dev")
	checkSQL(t, base, "INSERT INTO users (id,name) VALUES (?,?),(?,?)", 1, "Ada", 2, "Lin")
}

func TestOnDuplicateKeyUpdateRequiresAliasAndAssignments(t *testing.T) {
	base := squirrel.Insert("users").Values(1, "Ada")
	for name, query := range map[string]squirrel.InsertBuilder{
		"blank alias":       base.OnDuplicateKeyUpdate(" ", squirrel.Eq{"name": "Ada"}),
		"invalid alias":     base.OnDuplicateKeyUpdate("incoming, u", squirrel.Eq{"name": "Ada"}),
		"empty assignments": base.OnDuplicateKeyUpdate("incoming", nil),
		"empty column":      base.OnDuplicateKeyUpdate("incoming", squirrel.Eq{"": 1}),
	} {
		if _, _, err := query.ToSql(); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}

func TestOnDuplicateKeyUpdateRequiresInsertValues(t *testing.T) {
	update := squirrel.Eq{"name": squirrel.Expr("incoming.name")}
	selectUsers := squirrel.Select("id", "name").From("archive")
	base := squirrel.Insert("users").Values(1, "Ada").OnDuplicateKeyUpdate("incoming", update)
	for name, query := range map[string]squirrel.InsertBuilder{
		"replace":             squirrel.Replace("users").Values(1, "Ada").OnDuplicateKeyUpdate("incoming", update),
		"insert select":       squirrel.Insert("users").Select(selectUsers).OnDuplicateKeyUpdate("incoming", update),
		"select after upsert": base.Select(selectUsers),
		"duplicate clause":    base.OnDuplicateKeyUpdate("other", update),
		"target as alias":     base.Into("incoming"),
	} {
		if _, _, err := query.ToSql(); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}

func TestUpsertBeforeSuffix(t *testing.T) {
	query := squirrel.Insert("users").Columns("id", "name").
		OnDuplicateKeyUpdate("incoming", squirrel.Eq{"name": squirrel.Expr("incoming.name")}).
		Values(1, "Ada").Suffix("/* users */")
	checkSQL(t, query, "INSERT INTO users (id,name) VALUES (?,?) AS incoming "+
		"ON DUPLICATE KEY UPDATE name = incoming.name /* users */", 1, "Ada")
}
