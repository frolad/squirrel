package squirrel

import (
	"database/sql/driver"
	"reflect"
)

// In tests membership in a list of values, a slice, an array, or a SELECT.
// A []byte binds as one binary value. An empty list matches no rows.
func In(column string, values ...any) Sqlizer {
	return membership(column, values, false)
}

// NotIn builds a NOT IN predicate with the same inputs as [In].
// An empty list matches every row.
func NotIn(column string, values ...any) Sqlizer {
	return membership(column, values, true)
}

func membership(column string, values []any, negate bool) Sqlizer {
	var list any = values
	if len(values) == 1 {
		if query := scalarSubquery(values[0]); query != nil {
			if negate {
				return ConcatExpr(column, " NOT IN ", query)
			}
			return ConcatExpr(column, " IN ", query)
		}
		if !driver.IsValue(values[0]) {
			switch reflect.ValueOf(values[0]).Kind() {
			case reflect.Slice, reflect.Array:
				list = values[0]
			}
		}
	}
	if negate {
		return NotEq{column: list}
	}
	return Eq{column: list}
}

// Exists matches rows for which the subquery returns at least one row.
// The subquery may reference columns from the outer query.
func Exists(query SelectBuilder) Sqlizer {
	return ConcatExpr("EXISTS ", scalarSubquery(query))
}

// NotExists matches rows for which the subquery returns no rows.
func NotExists(query SelectBuilder) Sqlizer {
	return ConcatExpr("NOT ", Exists(query))
}

// Between tests whether column lies in the inclusive range from low to high.
// Either bound can be a value, a [Sqlizer], or a scalar SELECT.
func Between(column string, low, high any) Sqlizer {
	return Expr(column+" BETWEEN ? AND ?", scalarValue(low), scalarValue(high))
}

// NotBetween tests whether column lies outside the inclusive range from low to high.
// It accepts the same bounds as [Between].
func NotBetween(column string, low, high any) Sqlizer {
	return Expr(column+" NOT BETWEEN ? AND ?", scalarValue(low), scalarValue(high))
}

// Eq treats []byte as one binary parameter. A named list keeps individual
// byte arguments separate, while a []byte argument still binds as one value.
type scalarList[T Scalar] []T

// InList tests membership in a list of scalars of one type.
// An empty list matches no rows. Pass a slice with ... to bind each element.
func InList[T Scalar](column string, values ...T) Sqlizer {
	return Eq{column: scalarList[T](values)}
}

// NotInList excludes a list of scalars of one type.
// An empty list matches every row.
func NotInList[T Scalar](column string, values ...T) Sqlizer {
	return NotEq{column: scalarList[T](values)}
}

// BetweenValues binds both ends of an inclusive range as values of the same type.
// Use [Between] for expressions or subqueries.
func BetweenValues[T Scalar](column string, low, high T) Sqlizer {
	return boundSQL{column + " BETWEEN ? AND ?", []any{low, high}}
}

// NotBetweenValues binds two bounds of the same type in a NOT BETWEEN predicate.
// Use [NotBetween] for expressions or subqueries.
func NotBetweenValues[T Scalar](column string, low, high T) Sqlizer {
	return boundSQL{column + " NOT BETWEEN ? AND ?", []any{low, high}}
}
