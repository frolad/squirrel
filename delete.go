package squirrel

import (
	"bytes"
	"cmp"
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	"github.com/lann/builder"
)

var deleteSource = regexp.MustCompile(`(?i)^\s*(` + identifier + `(?:\.` + identifier + `)?)` +
	`(?:\s+(?:AS\s+)?(` + identifier + `))?\s*$`)

type deleteData struct {
	Joins      []Sqlizer
	CTEs       []Sqlizer
	Recursive  bool
	RunWith    BaseRunner
	Prefixes   []Sqlizer
	From       string
	WhereParts []Sqlizer
	OrderBys   []string
	Limit      string
	Suffixes   []Sqlizer
}

func (d *deleteData) Exec() (sql.Result, error) {
	if d.RunWith == nil {
		return nil, RunnerNotSet
	}
	return ExecWith(d.RunWith, d)
}

func (d *deleteData) ToSql() (sqlStr string, args []interface{}, err error) {
	if len(d.From) == 0 {
		err = fmt.Errorf("delete statements must specify a From table")
		return
	}

	sql := &bytes.Buffer{}

	args, err = appendPrefixes(sql, d.Prefixes, d.CTEs, d.Recursive)
	if err != nil {
		return
	}

	sql.WriteString("DELETE FROM ")
	if len(d.Joins) > 0 {
		parts := deleteSource.FindStringSubmatch(d.From)
		if parts == nil || strings.EqualFold(parts[2], "AS") {
			return "", nil, fmt.Errorf("joined DELETE requires one source table with an optional alias")
		}
		sql.WriteString(cmp.Or(parts[2], parts[1]))
		sql.WriteString(" USING ")
	}
	sql.WriteString(d.From)
	if len(d.Joins) > 0 {
		if len(d.OrderBys) > 0 || d.Limit != "" {
			return "", nil, fmt.Errorf("joined DELETE cannot use ORDER BY or LIMIT")
		}
		sql.WriteByte(' ')
		args, err = appendToSql(d.Joins, sql, " ", args)
		if err != nil {
			return
		}
	}

	if len(d.WhereParts) > 0 {
		sql.WriteString(" WHERE ")
		args, err = appendToSql(d.WhereParts, sql, " AND ", args)
		if err != nil {
			return
		}
	}

	if len(d.OrderBys) > 0 {
		sql.WriteString(" ORDER BY ")
		sql.WriteString(strings.Join(d.OrderBys, ", "))
	}

	if len(d.Limit) > 0 {
		sql.WriteString(" LIMIT ")
		sql.WriteString(d.Limit)
	}

	if len(d.Suffixes) > 0 {
		sql.WriteString(" ")
		args, err = appendToSql(d.Suffixes, sql, " ", args)
		if err != nil {
			return
		}
	}

	return sql.String(), args, nil
}

// Builder

// DeleteBuilder builds SQL DELETE statements.
type DeleteBuilder builder.Builder

func init() {
	builder.Register(DeleteBuilder{}, deleteData{})
}

// Runner methods

// RunWith sets a Runner (like database/sql.DB) to be used with e.g. Exec.
func (b DeleteBuilder) RunWith(runner BaseRunner) DeleteBuilder {
	return setRunWith(b, runner).(DeleteBuilder)
}

// Exec runs the statement using the runner set by RunWith.
func (b DeleteBuilder) Exec() (sql.Result, error) {
	data := builder.GetStruct(b).(deleteData)
	return data.Exec()
}

// SQL methods

// ToSql returns the SQL and its arguments in placeholder order without executing it.
func (b DeleteBuilder) ToSql() (string, []interface{}, error) {
	data := builder.GetStruct(b).(deleteData)
	return data.ToSql()
}

// MustSql builds the query into a SQL string and bound args.
// It panics if there are any errors.
func (b DeleteBuilder) MustSql() (string, []interface{}) {
	sql, args, err := b.ToSql()
	if err != nil {
		panic(err)
	}
	return sql, args
}

// Prefix adds an expression to the beginning of the query
func (b DeleteBuilder) Prefix(sql string, args ...interface{}) DeleteBuilder {
	return b.PrefixExpr(Expr(sql, args...))
}

// PrefixExpr adds an expression to the very beginning of the query
func (b DeleteBuilder) PrefixExpr(expr Sqlizer) DeleteBuilder {
	return builder.Append(b, "Prefixes", expr).(DeleteBuilder)
}

// From sets the table to be deleted from.
func (b DeleteBuilder) From(from string) DeleteBuilder {
	return builder.Set(b, "From", from).(DeleteBuilder)
}

// Where adds a condition, combining repeated calls with AND.
// Pass SQL with ? placeholders and arguments, a [Sqlizer], or a map as in [Eq].
func (b DeleteBuilder) Where(pred interface{}, args ...interface{}) DeleteBuilder {
	return builder.Append(b, "WhereParts", newWherePart(pred, args...)).(DeleteBuilder)
}

// OrderBy adds ORDER BY expressions to the query.
func (b DeleteBuilder) OrderBy(orderBys ...string) DeleteBuilder {
	return builder.Extend(b, "OrderBys", orderBys).(DeleteBuilder)
}

// Limit caps the number of rows affected by a single-table write. Joined writes reject LIMIT.
func (b DeleteBuilder) Limit(limit uint64) DeleteBuilder {
	return builder.Set(b, "Limit", fmt.Sprintf("%d", limit)).(DeleteBuilder)
}

// Suffix adds an expression to the end of the query
func (b DeleteBuilder) Suffix(sql string, args ...interface{}) DeleteBuilder {
	return b.SuffixExpr(Expr(sql, args...))
}

// SuffixExpr adds an expression to the end of the query
func (b DeleteBuilder) SuffixExpr(expr Sqlizer) DeleteBuilder {
	return builder.Append(b, "Suffixes", expr).(DeleteBuilder)
}

// Query runs the statement using the configured runner. The caller must close the rows.
func (b DeleteBuilder) Query() (*sql.Rows, error) {
	data := builder.GetStruct(b).(deleteData)
	return data.Query()
}

func (d *deleteData) Query() (*sql.Rows, error) {
	if d.RunWith == nil {
		return nil, RunnerNotSet
	}
	return QueryWith(d.RunWith, d)
}

// With adds a SELECT or VALUES expression that the DELETE can reference
// by name. The name is trusted SQL and may include a column list.
func (b DeleteBuilder) With(name string, query CTESource) DeleteBuilder {
	return builder.Append(b, "CTEs", cte(name, query)).(DeleteBuilder)
}

// WithRecursive adds a CTE that can reference itself and enables
// WITH RECURSIVE for the DELETE.
func (b DeleteBuilder) WithRecursive(name string, query SelectBuilder) DeleteBuilder {
	return builder.Set(b, "Recursive", true).(DeleteBuilder).With(name, query)
}
