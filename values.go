package squirrel

import "slices"

// ValuesBuilder builds a VALUES statement from rows of equal width for use on its own
// or as a common table expression.
type ValuesBuilder struct {
	width int
	rows  Sqlizer
}

// ValuesRow starts a VALUES statement with one row of values or SQL expressions.
// Use [ValuesRows] to enforce the column types at compile time.
//
//	ValuesRow(1, "Ada").Row(2, "Lin")
func ValuesRow(values ...any) ValuesBuilder {
	return ValuesBuilder{width: len(values)}.Row(values...)
}

// Row appends a row. Each row must have the same nonzero width as the first.
// ToSql reports a width mismatch.
func (b ValuesBuilder) Row(values ...any) ValuesBuilder {
	if len(values) == 0 || len(values) != b.width {
		b.rows = sqlError("VALUES requires nonempty rows of equal length")
		return b
	}
	b.rows = appendSQL(b.rows, ", ", Expr("ROW("+Placeholders(len(values))+")", scalarValues(values)...))
	return b
}

// ToSql renders VALUES ROW(...) with question mark placeholders
// and returns the arguments in row order.
func (b ValuesBuilder) ToSql() (string, []any, error) {
	return ConcatExpr("VALUES ", b.rows).ToSql()
}

func (b ValuesBuilder) cteBody() Sqlizer {
	// Dolt 2.8.4 rejects VALUES as the direct body of a CTE.
	return ConcatExpr("SELECT * FROM ", Alias(b, "v"))
}

func appendSQL(previous Sqlizer, separator string, next Sqlizer) Sqlizer {
	if previous == nil {
		return next
	}
	return ConcatExpr(previous, separator, next)
}

func scalarValues(values []any) []any {
	for i, value := range values {
		if subquery := scalarSubquery(value); subquery != nil {
			result := slices.Clone(values)
			result[i] = subquery
			for j := i + 1; j < len(result); j++ {
				result[j] = scalarValue(result[j])
			}
			return result
		}
	}
	return values
}

// TypedValuesBuilder keeps Row constrained to the tuple type inferred by ValuesRows.
type TypedValuesBuilder[C any, R tuple[C]] struct {
	values ValuesBuilder
}

// ValuesRows builds a VALUES statement from tuples of a single type.
// ToSql reports an empty input or a nil tuple pointer.
//
//	ValuesRows(Tuple2(1, "Ada")).Row(Tuple2(2, "Lin"))
func ValuesRows[C any, R tuple[C]](rows ...R) TypedValuesBuilder[C, R] {
	var b TypedValuesBuilder[C, R]
	if len(rows) == 0 {
		b.values.rows = sqlError("VALUES requires at least one row")
		return b
	}
	if hasNilTuple(rows) {
		b.values.rows = sqlError("VALUES cannot contain a nil row")
		return b
	}
	var columns C
	width := len(rows[0].columns(columns))
	b.values.rows = bindTuples(rows, width, "ROW", ", ")
	return b
}

// Row appends a tuple with the same width and column types as the first row.
func (b TypedValuesBuilder[C, R]) Row(row R) TypedValuesBuilder[C, R] {
	next := ValuesRows(row)
	b.values.rows = appendSQL(b.values.rows, ", ", next.values.rows)
	return b
}

// ToSql renders VALUES ROW(...) and binds each tuple field as a value
// in row order, even when the field's type implements [Sqlizer].
func (b TypedValuesBuilder[C, R]) ToSql() (string, []any, error) {
	return b.values.ToSql()
}

func (b TypedValuesBuilder[C, R]) cteBody() Sqlizer {
	return b.values.cteBody()
}
