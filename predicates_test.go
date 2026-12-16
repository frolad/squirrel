package squirrel_test

import (
	"testing"
	"time"

	"github.com/frolad/squirrel"
)

func TestInList(t *testing.T) {
	query := squirrel.Select("id").From("users").
		Where(squirrel.In("id", []int{1, 2})).
		Where(squirrel.NotIn("name", "Ada", "Lin")).
		Where(squirrel.In("digest", []byte{3, 4}))
	checkSQL(t, query, "SELECT id FROM users WHERE id IN (?,?) AND name NOT IN (?,?) AND digest IN (?)",
		1, 2, "Ada", "Lin", []byte{3, 4})
	checkSQL(t, squirrel.Select("1").Where(squirrel.In("id", []int{})).Where(squirrel.NotIn("id")),
		"SELECT 1 WHERE (1=0) AND (1=1)")
}

func TestInSubquery(t *testing.T) {
	stmt := squirrel.StatementBuilder
	orders := stmt.Select("user_id").From("orders").Where("status = ?", "paid")
	query := stmt.Select("id").From("users").Where("active = ?", true).
		Where(squirrel.In("id", orders)).Where(squirrel.NotIn("id", &orders))
	checkSQL(t, query, "SELECT id FROM users WHERE active = ? AND id IN "+
		"(SELECT user_id FROM orders WHERE status = ?) AND id NOT IN "+
		"(SELECT user_id FROM orders WHERE status = ?)", true, "paid", "paid")
}

func TestExists(t *testing.T) {
	stmt := squirrel.StatementBuilder
	base := stmt.Select("u.id").From("users u").Where("u.active = ?", true)
	orders := stmt.Select("1").From("orders o").Where("o.user_id = u.id").Where("o.status = ?", "paid")
	checkSQL(t, base.Where(squirrel.Exists(orders)).Where(squirrel.NotExists(orders.Where("o.total > ?", 100))),
		"SELECT u.id FROM users u WHERE u.active = ? AND EXISTS "+
			"(SELECT 1 FROM orders o WHERE o.user_id = u.id AND o.status = ?) AND NOT EXISTS "+
			"(SELECT 1 FROM orders o WHERE o.user_id = u.id AND o.status = ? AND o.total > ?)", true, "paid", "paid", 100)
}

func TestBetween(t *testing.T) {
	stmt := squirrel.StatementBuilder
	low := stmt.Select("MIN(total)").From("orders").Where("user_id = ?", 3)
	query := stmt.Select("id").From("orders").
		Where(squirrel.Between("total", low, 200)).
		Where(squirrel.NotBetween("id", 5, squirrel.Expr("? + 1", 10)))
	checkSQL(t, query, "SELECT id FROM orders WHERE total BETWEEN "+
		"(SELECT MIN(total) FROM orders WHERE user_id = ?) AND ? AND id NOT BETWEEN ? AND ? + 1",
		3, 200, 5, 10)
}

func TestTypedInList(t *testing.T) {
	type userID int64
	ids := []userID{7, 9}
	query := squirrel.Select("id").From("users").
		Where(squirrel.InList("id", ids...)).
		Where(squirrel.NotInList("level", byte(1), byte(2))).
		Where(squirrel.InList("digest", []byte{3, 4})).
		Where(squirrel.NotInList("role", roleName("guest")))
	checkSQL(t, query, "SELECT id FROM users WHERE id IN (?,?) AND level NOT IN (?,?) "+
		"AND digest IN (?) AND role NOT IN (?)", userID(7), userID(9), byte(1), byte(2), []byte{3, 4}, roleName("guest"))
}

func TestTypedEmptyLists(t *testing.T) {
	var levels []byte
	query := squirrel.Select("1").Where(squirrel.InList("level", levels...)).
		Where(squirrel.NotInList[byte]("level"))
	checkSQL(t, query, "SELECT 1 WHERE (1=0) AND (1=1)")
}

func TestBetweenValues(t *testing.T) {
	query := squirrel.Select("id").From("users").
		Where(squirrel.BetweenValues("age", 18, 65)).
		Where(squirrel.NotBetweenValues("role", roleName("a"), roleName("b")))
	checkSQL(t, query, "SELECT id FROM users WHERE age BETWEEN ? AND ? AND role NOT BETWEEN ? AND ?",
		18, 65, roleName("a"), roleName("b"))
}

func TestBetweenValuesTime(t *testing.T) {
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(24*time.Hour - time.Microsecond)
	checkSQL(t, squirrel.BetweenValues("created_at", start, end),
		"created_at BETWEEN ? AND ?", start, end)
}

func TestNotBetweenValuesNamedTimestamps(t *testing.T) {
	type unixSeconds int64
	start, end := unixSeconds(100), unixSeconds(200)
	checkSQL(t, squirrel.NotBetweenValues("created_unix", start, end),
		"created_unix NOT BETWEEN ? AND ?", start, end)
}
