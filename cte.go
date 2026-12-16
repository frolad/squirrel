package squirrel

import (
	"bytes"
	"reflect"
)

// CTESource limits WITH to the supported SELECT and VALUES builders.
type CTESource interface {
	cteBody() Sqlizer
}

func (b SelectBuilder) cteBody() Sqlizer {
	return b
}

func cte(name string, query CTESource) Sqlizer {
	source := reflect.ValueOf(query)
	if query == nil || (source.Kind() == reflect.Pointer && source.IsNil()) {
		return sqlError("WITH requires a SELECT or VALUES query")
	}
	return ConcatExpr(name, " AS (", query.cteBody(), ")")
}

func appendPrefixes(sql *bytes.Buffer, prefixes, ctes []Sqlizer, recursive bool) ([]any, error) {
	var args []any
	var err error
	if len(prefixes) > 0 {
		args, err = appendToSql(prefixes, sql, " ", args)
		if err != nil {
			return nil, err
		}
		sql.WriteByte(' ')
	}
	if len(ctes) > 0 {
		sql.WriteString("WITH ")
		if recursive {
			sql.WriteString("RECURSIVE ")
		}
		args, err = appendToSql(ctes, sql, ", ", args)
		if err != nil {
			return nil, err
		}
		sql.WriteByte(' ')
	}
	return args, nil
}
