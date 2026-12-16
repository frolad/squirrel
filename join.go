package squirrel

import (
	"strings"

	"github.com/lann/builder"
)

// JoinSelect joins a subquery as a derived table. Supply a nonempty alias
// and the condition without the ON keyword. The args bind to the condition.
func (b SelectBuilder) JoinSelect(query SelectBuilder, alias, on string, args ...any) SelectBuilder {
	return b.JoinClause(ConcatExpr("JOIN ", joinedSelect(query, alias, on, args)))
}

// LeftJoinSelect left joins a subquery and keeps unmatched rows from the left.
// Supply an alias and an ON condition as in [SelectBuilder.JoinSelect].
func (b SelectBuilder) LeftJoinSelect(query SelectBuilder, alias, on string, args ...any) SelectBuilder {
	return b.JoinClause(ConcatExpr("LEFT JOIN ", joinedSelect(query, alias, on, args)))
}

// JoinLateral joins a subquery that can reference tables to its left.
// Supply an alias and a condition without the ON keyword. Use "TRUE" to accept
// every row the subquery returns. The args bind to the condition.
func (b SelectBuilder) JoinLateral(query SelectBuilder, alias, on string, args ...any) SelectBuilder {
	return b.JoinClause(ConcatExpr("JOIN LATERAL ", joinedSelect(query, alias, on, args)))
}

// LeftJoinLateral keeps each left row even when the lateral subquery
// produces no match. The alias, condition, and args follow [SelectBuilder.JoinLateral].
func (b SelectBuilder) LeftJoinLateral(query SelectBuilder, alias, on string, args ...any) SelectBuilder {
	return b.JoinClause(ConcatExpr("LEFT JOIN LATERAL ", joinedSelect(query, alias, on, args)))
}

func joinedSelect(query SelectBuilder, alias, on string, args []any) Sqlizer {
	if strings.TrimSpace(alias) == "" || strings.TrimSpace(on) == "" {
		return sqlError("joining a SELECT requires an alias and ON condition")
	}
	return ConcatExpr(Alias(query, alias), " ON ", Expr(on, args...))
}

// Join adds a table and ON condition before SET, binding args in the join.
// Joined updates reject ORDER BY and LIMIT.
//
//	Update("users AS u").Join("orders o ON o.user_id = u.id AND o.status = ?", "paid").
//		Set("u.active", true)
func (b UpdateBuilder) Join(join string, args ...any) UpdateBuilder {
	return builder.Append(b, "Joins", writeJoin(join, args)).(UpdateBuilder)
}

// Join adds a table and ON condition, binding args in the join.
// Only rows from the original table are deleted. If it has an alias, the alias
// becomes the delete target. Joined deletes reject ORDER BY and LIMIT.
func (b DeleteBuilder) Join(join string, args ...any) DeleteBuilder {
	return builder.Append(b, "Joins", writeJoin(join, args)).(DeleteBuilder)
}

func writeJoin(join string, args []any) Sqlizer {
	if strings.TrimSpace(join) == "" {
		return sqlError("JOIN requires a table")
	}
	return Expr("JOIN "+join, args...)
}

const identifier = "(?:[a-zA-Z0-9_$]+|`(?:[^`]|``)+`)"
