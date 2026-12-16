package squirrel

import (
	"reflect"
	"strings"
)

//go:generate go run github.com/frolad/squirrel/internal/generate

type tuple[C any] interface {
	columns(C) []string
	appendArgs([]any) []any
}

// TupleIn matches rows whose columns equal one of the supplied tuples.
// The column count must match the tuple width. All rows must have the same type.
// An empty list matches no rows. A nil row pointer causes ToSql to return an error.
//
//	TupleIn([2]string{"user_id", "role"}, Tuple2(1, "owner"), Tuple2(2, "admin"))
func TupleIn[C any, R tuple[C]](columns C, rows ...R) Sqlizer {
	if len(rows) == 0 {
		return Expr("(1=0)")
	}
	if hasNilTuple(rows) {
		return sqlError("tuple IN cannot contain a nil row")
	}
	names := rows[0].columns(columns)
	for _, name := range names {
		if strings.TrimSpace(name) == "" {
			return sqlError("tuple IN requires a name for every column")
		}
	}
	placeholders := bindTuples(rows, len(names), "", ",")
	placeholders.sql = "(" + strings.Join(names, ", ") + ") IN (" + placeholders.sql + ")"
	return placeholders
}

func hasNilTuple[R any](rows []R) bool {
	if reflect.TypeFor[R]().Kind() != reflect.Pointer {
		return false
	}
	for _, row := range rows {
		if reflect.ValueOf(row).IsNil() {
			return true
		}
	}
	return false
}

func bindTuples[C any, R tuple[C]](rows []R, width int, prefix, separator string) boundSQL {
	group := prefix + "(" + Placeholders(width) + ")"
	args := make([]any, 0, width*len(rows))
	for _, row := range rows {
		args = row.appendArgs(args)
	}
	return boundSQL{group + strings.Repeat(separator+group, len(rows)-1), args}
}
