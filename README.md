# Squirrel for MySQL and Dolt

A Go 1.27 fork of [Masterminds/squirrel](https://github.com/Masterminds/squirrel).
Import `github.com/frolad/squirrel` as `squirrel`. All builders use `?` placeholders.

## Build a query

```go
paid := squirrel.Select("user_id").From("orders").Where("status = ?", "paid")
query := squirrel.Select("id", "name").From("users").
    With("paid", paid).
    Where(squirrel.In("id", squirrel.Select("user_id").From("paid"))).
    Where(squirrel.BetweenValues("age", 18, 65)).
    OrderBy("id").Limit(10)

statement, args, err := query.ToSql()
```

```sql
WITH paid AS (SELECT user_id FROM orders WHERE status = ?)
SELECT id, name FROM users
WHERE id IN (SELECT user_id FROM paid) AND age BETWEEN ? AND ?
ORDER BY id LIMIT 10
```

The arguments are `"paid"`, `18`, and `65`, in SQL order. Check `err` before using the
statement and arguments with `database/sql`. To execute directly, use
`query.RunWith(db).QueryContext(ctx)` and close the returned rows.

Methods return new builders. Keep the result of each call. Pass data as arguments.
Use trusted SQL for table names, aliases, column names, join conditions and raw fragments.

## Compose queries

- `With` and `WithRecursive` add CTEs to SELECT, UPDATE and DELETE.
  For INSERT … SELECT, attach the CTE to the SELECT.
- `SetOp` accepts `Union`, `UnionAll`, `Intersect`, `IntersectAll`, `Except` and
  `ExceptAll`. Operations run in call order. Add ordering or pagination before
  `SetOp` to limit an operand, or afterward to limit the combined rows.
- `JoinSelect` and `LeftJoinSelect` join a derived table. `JoinLateral` and
  `LeftJoinLateral` let that table reference columns to its left.
- `WithRollup` adds subtotals and a grand total to `GroupBy`.
- `Exists`, `NotExists`, `In`, `NotIn`, `Between` and `NotBetween` accept subqueries.
  For values of one scalar type, use `InList`, `NotInList`, `BetweenValues` and
  `NotBetweenValues`.

```go
users := squirrel.Select("id").From("users").OrderBy("id").Limit(5)
guests := squirrel.Select("id").From("guests")
all := users.SetOp(squirrel.UnionAll, guests).OrderBy("id").Limit(10)
```

## Typed rows

`Tuple2` through `Tuple8` keep each column's Go type. The compiler checks tuple
width, column count and consistent types across rows. Named scalar types,
`[]byte` and `time.Time` are supported. A nil tuple pointer produces a `ToSql` error.

```go
members := squirrel.TupleIn([2]string{"user_id", "role"},
    squirrel.Tuple2(1, "owner"),
    squirrel.Tuple2(2, "member"),
)
query := squirrel.Select("user_id").From("memberships").Where(members)

people := squirrel.ValuesRows(squirrel.Tuple2(1, "Ada")).Row(squirrel.Tuple2(2, "Lin"))
names := squirrel.Select("name").From("people").With("people(id, name)", people)
```

For rows containing SQL expressions, use `ValuesRow(1, "Ada").Row(2, squirrel.Expr("UPPER(?)", "lin"))`.
Each row must have the same nonzero width. Inside a CTE, Squirrel wraps VALUES
in a derived table for Dolt.

## Writes

```go
upsert := squirrel.Insert("users").Columns("id", "name").Values(1, "Ada").
    OnDuplicateKeyUpdate("incoming", squirrel.Eq{"name": squirrel.Expr("incoming.name")})

update := squirrel.Update("users AS u").
    Join("orders o ON o.user_id = u.id AND o.status = ?", "paid").
    Set("u.active", true)

deletion := squirrel.Delete("users AS u").
    Join("orders o ON o.user_id = u.id AND o.status = ?", "void")
```

The joined DELETE targets only `u`. Joined writes reject ORDER BY and LIMIT.
`OnDuplicateKeyUpdate` requires INSERT with VALUES and a distinct incoming row alias.

## Migrating from Masterminds

- Change the import to `github.com/frolad/squirrel`. Remove `PlaceholderFormat`
  calls and use `?` for every bound argument.
- Use `Like` or `NotLike` with an appropriate collation in place of `ILike` or `NotILike`.
- Replace UPDATE FROM and UPDATE FROM SELECT with MySQL join syntax.
  OFFSET is available on SELECT only. Pair it with LIMIT.
- A bare SELECT in `Column`, `Set`, `SetMap` or `Values` is parenthesized as a
  scalar subquery. `Insert(...).Select(...)` still provides the source rows.

## Agent skill

[.agents/skills/squirrel](.agents/skills/squirrel) is a skill that teaches a coding agent to
write queries with this package. To use it in a Go project, copy the folder into the skills
folder your agent reads, such as `.agents/skills/` or `.claude/skills/`.

Then try a request like this one.

> Use the squirrel skill to return each user’s latest paid order, including users without a match. Test the SQL and bound arguments.

## Development

Run these commands from the module root. The unit and compiler tests run without a database.

```sh
go generate github.com/frolad/squirrel
go test -race github.com/frolad/squirrel/...
go vet github.com/frolad/squirrel/...
```

The normal test run includes the fuzz seeds. To explore more inputs and measure
query rendering time and allocations, run each command separately.

```sh
go test -run '^$' -fuzz '^FuzzValuesRowBindings$' -fuzztime=30s github.com/frolad/squirrel
go test -run '^$' -fuzz '^FuzzSetOperations$' -fuzztime=30s github.com/frolad/squirrel
go test -run '^$' -bench '^Benchmark(SelectToSQL|TupleBuilders)$' -benchmem github.com/frolad/squirrel
```

The SELECT benchmarks render prebuilt queries. The tuple benchmarks build and
render predicates and VALUES statements for 1, 100 and 1,000 rows.

The separate integration module uses the MySQL driver for both engines. Set
`SQUIRREL_TEST_DSN` to a disposable database with permission to create and drop
tables. The tests skip when the variable is unset. The suite uses
`squirrel_integration` and, for joined writes, `squirrel_matches`. Each test
fails setup if a required table already exists and drops only tables it created.

```sh
go -C "$PWD/integration" test -count=2 github.com/frolad/squirrel/integration
```

CI runs the integration suite against MySQL 8.4 and Dolt 2.8.4.

## License

MIT. The original copyright notices are preserved in the license.
