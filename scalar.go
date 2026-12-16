package squirrel

import "time"

// Scalar admits simple Go values, including named IDs, plus SQL binary and time values.
type Scalar interface {
	~bool | ~string | ~float32 | ~float64 |
		~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~[]byte | time.Time
}

// Expr would expand a named scalar with a ToSql method as SQL.
type boundSQL struct {
	sql  string
	args []any
}

// ToSql returns the prepared fragment and its arguments without expanding
// values that implement [Sqlizer].
func (p boundSQL) ToSql() (string, []any, error) {
	return p.sql, p.args, nil
}
