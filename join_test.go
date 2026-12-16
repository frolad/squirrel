package squirrel_test

import (
	"testing"

	"github.com/frolad/squirrel"
)

func TestJoinSelect(t *testing.T) {
	stmt := squirrel.StatementBuilder
	base := stmt.Select("u.id").From("users u").Where("u.active = ?", true)
	orders := stmt.Select("user_id", "total").From("orders").Where("status = ?", "paid")
	query := base.JoinSelect(orders, "o", "o.user_id = u.id AND o.total > ?", 5).
		LeftJoinSelect(orders.Limit(1), "p", "p.user_id = u.id")
	checkSQL(t, query, "SELECT u.id FROM users u JOIN "+
		"(SELECT user_id, total FROM orders WHERE status = ?) AS o ON o.user_id = u.id AND o.total > ? "+
		"LEFT JOIN (SELECT user_id, total FROM orders WHERE status = ? LIMIT 1) AS p ON p.user_id = u.id "+
		"WHERE u.active = ?", "paid", 5, "paid", true)
	checkSQL(t, base, "SELECT u.id FROM users u WHERE u.active = ?", true)
}

func TestJoinSelectRequiresAliasAndCondition(t *testing.T) {
	base := squirrel.Select("u.id").From("users u")
	orders := squirrel.Select("user_id").From("orders")
	for _, query := range []squirrel.SelectBuilder{
		base.JoinSelect(orders, "", "TRUE"),
		base.LeftJoinSelect(orders, "o", " "),
	} {
		if _, _, err := query.ToSql(); err == nil {
			t.Error("accepted a derived join without an alias or condition")
		}
	}
}

func TestJoinLateral(t *testing.T) {
	stmt := squirrel.StatementBuilder
	base := stmt.Select("u.id", "o.total").From("users u").Where("u.active = ?", true)
	latest := stmt.Select("total").From("orders").Where("user_id = u.id").
		Where("total >= ?", 5).OrderBy("id DESC").Limit(1)
	for join, query := range map[string]squirrel.SelectBuilder{
		"JOIN":      base.JoinLateral(latest, "o", "o.total > ?", 15),
		"LEFT JOIN": base.LeftJoinLateral(latest, "o", "o.total > ?", 15),
	} {
		checkSQL(t, query, "SELECT u.id, o.total FROM users u "+join+" LATERAL "+
			"(SELECT total FROM orders WHERE user_id = u.id AND total >= ? ORDER BY id DESC LIMIT 1) "+
			"AS o ON o.total > ? WHERE u.active = ?", 5, 15, true)
	}
}

func TestJoinedWrites(t *testing.T) {
	stmt := squirrel.StatementBuilder
	paid := stmt.Select("user_id").From("orders").Where("status = ?", "paid")
	base := stmt.Update("users AS u").Set("u.active", true).Where("u.id > ?", 4)
	query := base.Join("paid p ON p.user_id = u.id AND u.team = ?", 7).
		Join("teams t ON t.id = u.team AND t.active = ?", true).With("paid", paid)
	checkSQL(t, query, "WITH paid AS (SELECT user_id FROM orders WHERE status = ?) "+
		"UPDATE users AS u JOIN paid p ON p.user_id = u.id AND u.team = ? "+
		"JOIN teams t ON t.id = u.team AND t.active = ? SET u.active = ? WHERE u.id > ?",
		"paid", 7, true, true, 4)
	checkSQL(t, base, "UPDATE users AS u SET u.active = ? WHERE u.id > ?", true, 4)
	deletion := stmt.Delete("users AS u").Where("u.id = ?", 9).
		Join("orders o ON o.user_id = u.id AND o.status = ?", "void")
	checkSQL(t, deletion, "DELETE FROM u USING users AS u JOIN orders o ON o.user_id = u.id "+
		"AND o.status = ? WHERE u.id = ?", "void", 9)
}

func TestJoinedDeleteTarget(t *testing.T) {
	for source, target := range map[string]string{
		"users":                     "users",
		"users u":                   "u",
		"users as u":                "u",
		"`users` AS `active users`": "`active users`",
	} {
		query := squirrel.Delete("archive").Join("orders o ON o.user_id = " + target + ".id").From(source)
		checkSQL(t, query, "DELETE FROM "+target+" USING "+source+" JOIN orders o ON o.user_id = "+target+".id")
	}
}

func TestJoinedDeleteRejectsAmbiguousTarget(t *testing.T) {
	for _, source := range []string{"users u, orders o", "users AS", "users JOIN guests g", ""} {
		if _, _, err := squirrel.Delete(source).Join("teams t ON TRUE").ToSql(); err == nil {
			t.Errorf("accepted ambiguous delete source %q", source)
		}
	}
}

func TestJoinedWriteRejectsInvalidClauses(t *testing.T) {
	update := squirrel.Update("users").Set("active", true).Join("teams ON teams.id = users.team")
	deletion := squirrel.Delete("users").Join("orders ON orders.user_id = users.id")
	for name, query := range map[string]squirrel.Sqlizer{
		"update limit": update.Limit(1),
		"delete order": deletion.OrderBy("users.id"),

		"missing table": update.Table(""),
		"empty join":    deletion.Join(" "),
	} {
		if _, _, err := query.ToSql(); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}
