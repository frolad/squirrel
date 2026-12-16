package squirrel_test

import (
	"testing"

	"github.com/frolad/squirrel"
)

func TestValuesSubquery(t *testing.T) {
	latest := squirrel.Select("MAX(id)").From("orders").Where("user_id = ?", 7)
	row := []any{7, latest, squirrel.Expr("COALESCE(?, 0)", 4)}
	for _, insert := range []struct {
		verb    string
		builder squirrel.InsertBuilder
	}{
		{"INSERT", squirrel.Insert("log")},
		{"REPLACE", squirrel.Replace("log")},
	} {
		t.Run(insert.verb, func(t *testing.T) {
			query := insert.builder.Values(row...).Values(8, nil, 0)
			checkSQL(t, query, insert.verb+" INTO log VALUES "+
				"(?,(SELECT MAX(id) FROM orders WHERE user_id = ?),COALESCE(?, 0)),(?,?,?)", 7, 7, 4, 8, nil, 0)
		})
	}
	if _, ok := row[1].(squirrel.SelectBuilder); !ok {
		t.Fatal("Values changed the caller's slice")
	}
}

func TestValuesMultipleSubqueries(t *testing.T) {
	latest := squirrel.Select("MAX(id)").From("orders").Where("user_id = ?", 7)
	count := squirrel.Select("COUNT(*)").From("orders").Where("user_id = ?", 8)
	query := squirrel.Insert("log").Values(latest, &count, squirrel.Expr("(?)", latest))
	checkSQL(t, query, "INSERT INTO log VALUES ((SELECT MAX(id) FROM orders WHERE user_id = ?),"+
		"(SELECT COUNT(*) FROM orders WHERE user_id = ?),(SELECT MAX(id) FROM orders WHERE user_id = ?))", 7, 8, 7)
}

func TestUpdateSetSubquery(t *testing.T) {
	latest := squirrel.Select("MAX(id)").From("orders").Where("user_id = ?", 7)
	query := squirrel.Update("users").
		Set("active", true).
		Set("last_order_id", latest).
		Where("id = ?", 7)

	checkSQL(t, query, "UPDATE users SET active = ?, last_order_id = "+
		"(SELECT MAX(id) FROM orders WHERE user_id = ?) WHERE id = ?", true, 7, 7)
}

func TestSetMapSubquery(t *testing.T) {
	stmt := squirrel.StatementBuilder
	latest := stmt.Select("id").From("orders").Where("user_id = ?", 7).
		OrderBy("id DESC").Limit(1)
	values := squirrel.Eq{"last_order_id": latest, "active": true}

	t.Run("update", func(t *testing.T) {
		query := stmt.Update("users").SetMap(values).Where("id = ?", 8)
		checkSQL(t, query, "UPDATE users SET active = ?, last_order_id = "+
			"(SELECT id FROM orders WHERE user_id = ? ORDER BY id DESC LIMIT 1) WHERE id = ?", true, 7, 8)
	})
	t.Run("insert", func(t *testing.T) {
		checkSQL(t, stmt.Insert("users").SetMap(values), "INSERT INTO users (active,last_order_id) "+
			"VALUES (?,(SELECT id FROM orders WHERE user_id = ? ORDER BY id DESC LIMIT 1))", true, 7)
	})
	t.Run("replace", func(t *testing.T) {
		checkSQL(t, stmt.Replace("users").SetMap(values), "REPLACE INTO users (active,last_order_id) "+
			"VALUES (?,(SELECT id FROM orders WHERE user_id = ? ORDER BY id DESC LIMIT 1))", true, 7)
	})
	if _, ok := values["last_order_id"].(squirrel.SelectBuilder); !ok {
		t.Fatal("SetMap changed the caller's map")
	}
}

func TestInvalidScalarSubquery(t *testing.T) {
	invalid := squirrel.Select().From("orders")
	for name, query := range map[string]squirrel.Sqlizer{
		"set":        squirrel.Update("users").Set("last_order_id", invalid),
		"nil select": squirrel.Update("users").Set("last_order_id", (*squirrel.SelectBuilder)(nil)),
		"set map":    squirrel.Update("users").SetMap(squirrel.Eq{"last_order_id": invalid}),
		"values":     squirrel.Insert("log").Values(invalid),
		"column":     squirrel.Select("id").Column(invalid).From("users"),
	} {
		if _, _, err := query.ToSql(); err == nil {
			t.Errorf("%s accepted an invalid SELECT", name)
		}
	}
}

func TestUpdateSetSelectPointer(t *testing.T) {
	latest := squirrel.Select("MAX(id)").From("orders").Where("user_id = ?", 7)
	checkSQL(t, squirrel.Update("users").Set("last_order_id", &latest),
		"UPDATE users SET last_order_id = (SELECT MAX(id) FROM orders WHERE user_id = ?)", 7)
}

func TestColumnSubquery(t *testing.T) {
	ids := squirrel.Select("id").From("orders").Where("user_id = ?", 7).
		SetOp(squirrel.UnionAll, squirrel.Select("id").From("archive").Where("user_id = ?", 8))
	latest := squirrel.Select("MAX(id)").From("ids").With("ids", ids)
	query := squirrel.Select("name").Column(latest).From("users").Where("id = ?", 9)

	checkSQL(t, query, "SELECT name, (WITH ids AS (SELECT id FROM orders WHERE user_id = ? "+
		"UNION ALL SELECT id FROM archive WHERE user_id = ?) SELECT MAX(id) FROM ids) "+
		"FROM users WHERE id = ?", 7, 8, 9)
}
