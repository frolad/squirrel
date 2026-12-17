---
name: squirrel
description: Write, adapt, or debug Go queries with github.com/frolad/squirrel for MySQL and Dolt. Use for applications consuming this fork or explicitly migrating to it from Masterminds Squirrel.
---

# Squirrel queries in Go

Use `import "github.com/frolad/squirrel"` and the package name `squirrel`. Check the version selected by the consuming project and follow nearby query code. For uncertain signatures, run `go doc github.com/frolad/squirrel.SelectBuilder` or look up the relevant symbol in that module. Preserve the caller's context, connection or transaction, and result types.

The module requires Go 1.27 and is tested on MySQL 8.4 and Dolt 2.8.4. Adding it to a project on an older Go raises that project's `go` directive, so tell the user before doing it.

## Build and bind

Keep the returned builder when adding a condition. Pass subqueries as builders so arguments stay in SQL order, even when the calls are in a different order.

```go
paid := squirrel.Select("user_id").From("orders").Where("status = ?", "paid")
q := squirrel.Select("id", "name").From("users").
    Where("team_id = ?", 7).
    With("paid", paid).
    Where(squirrel.In("id", squirrel.Select("user_id").From("paid")))
if activeOnly {
    q = q.Where(squirrel.Eq{"active": true})
}
```

With `activeOnly` true, expect arguments `"paid", 7, true`. The CTE renders first.

- Use `?` for data. Table names, aliases, map keys, sort expressions and raw fragments are SQL. Map external choices to known identifiers and directions.
- Use `squirrel.Eq{"deleted_at": nil}` for IS NULL. Repeated `Where` calls combine with AND. Group alternatives with `squirrel.Or{...}`.
- For a typed slice, use `squirrel.InList("id", ids...)`. `squirrel.In("id", ids)` accepts a slice directly and generates one placeholder per element. It also accepts a SELECT. `In("digest", data)` binds `[]byte` as one binary value. Use `InList("level", data...)` for individual bytes.
- An empty list makes `In` and `InList` false, `NotIn` and `NotInList` true. Decide whether an absent filter and an empty list mean different things, especially on writes.
- Use `BetweenValues` for two bounds of one scalar type and `Between` for mixed expressions or subqueries. Use `Exists` or `NotExists` for correlated existence checks. Prefer `NotExists` to `NotIn` with a SELECT that can return NULL: one NULL makes `NOT IN` match no rows.
- For SQL without a dedicated builder, use `squirrel.Expr` with bound values. It expands `Sqlizer` arguments inline. A string such as `"incoming.name"` passed as a value binds literally.

## Compose reads

- `With(name, source)` accepts SELECT or VALUES on SELECT, UPDATE and DELETE. For INSERT … SELECT, attach the CTE to the source SELECT. For recursion, use `WithRecursive("seq(n)", seed.SetOp(squirrel.UnionAll, step))`.
- `left.SetOp(squirrel.UnionAll, right)` groups chained operations in call order. Choose `Union`, `Intersect`, `Except` or their `All` variants according to duplicate semantics. Ordering and limits before `SetOp` affect that operand. Apply them afterward for the combined result. Pair SELECT offsets with a limit.
- Use `FromSelect(sub, "s")` for a derived table. For `JoinSelect` and `LeftJoinSelect`, pass the alias and condition separately, as in `JoinSelect(sub, "s", "s.user_id = u.id AND s.total > ?", minTotal)`. Omit the ON keyword.
- Use `JoinLateral` when the subquery refers to a table on its left. For the latest match per user, correlate inside the subquery, apply a deterministic order and `Limit(1)`, then use `LeftJoinLateral(latest, "latest", "TRUE")` to keep users without matches. Filtering right-side columns in the outer WHERE can discard those rows.
- A bare SELECT in `Column`, `Set`, `SetMap` or `Values` becomes a scalar subquery. Ensure it returns one column and at most one row.
- Use `GroupBy(...).WithRollup()` for subtotals. Account for NULL grouping keys when scanning total rows.

## Typed rows and writes

```go
pair := squirrel.Tuple2(7, "owner")
filter := squirrel.TupleIn([2]string{"user_id", "role"}, pair)
rows := squirrel.ValuesRows(pair).Row(squirrel.Tuple2(8, "member"))
```

`Tuple2` through `Tuple8` infer a scalar type per column. Match the column array width and pass tuples of the same type to `ValuesRows` and its `Row` method. Use `ValuesRow(...).Row(...)` for expressions or NULLs. Both forms build VALUES statements usable with `With("members(user_id, role)", rows)`. For INSERT rows use `Insert(...).Columns(...).Values(...)`. Each `Values` call adds one row. With no rows `ToSql` returns an error, so return early for an empty batch.

```go
upsert := squirrel.Insert("users").Columns("id", "name").Values(7, "Ada").
    OnDuplicateKeyUpdate("incoming", squirrel.Eq{"name": squirrel.Expr("incoming.name")})
```

The incoming alias must differ from the target table. This upsert form requires INSERT with VALUES.

For joined writes, include ON in the `Join` string. Join arguments precede SET and WHERE arguments. Preserve tenant and row filters. Joined writes reject ORDER BY and LIMIT.

`squirrel.Delete("memberships AS m").Join("users u ON u.id = m.user_id AND u.active = ?", false).Where("m.tenant_id = ?", tenantID)` emits `DELETE FROM m USING memberships AS m JOIN …`. Only matching memberships are deleted.

## Performance

Send a list in one statement, not one statement per element. Every statement is a round trip, and three with go-sql-driver/mysql's defaults: prepare, execute, close. `In`, `InList`, `TupleIn` and multi-row `Values` emit one placeholder per value, and a prepared statement holds at most 65,535, so split larger inputs into chunks. Run the chunks in the caller's transaction when the batch must stay all-or-nothing. When the code needs each new row's auto-increment id right away, insert one row at a time: a multi-row INSERT reports only the first row's id.

```go
for chunk := range slices.Chunk(members, 1000) {
    q := squirrel.Insert("memberships").Columns("tenant_id", "user_id", "role")
    for _, m := range chunk {
        q = q.Values(tenantID, m.UserID, m.Role)
    }
    if _, err := q.RunWith(tx).ExecContext(ctx); err != nil {
        return err
    }
}
```

An empty `members` runs no statement.

- A lateral join or a scalar subquery runs once per outer row. Check that an index covers its filter and order.
- Keep an indexed column bare in a predicate. Wrapping it, as in `LOWER(name) LIKE ?`, turns an index range read into a scan of every row. With a case-insensitive collation, `Like` already ignores case.
- `Offset` reads and discards every skipped row, so pages get slower the deeper they go. Mention this when a query can page deep.
- Where performance can be an issue, such as a large table or a per-row subquery, test the query against the project's database and run `q.Prefix("EXPLAIN")` on it. Check that the plan uses the intended index. Say so when no database is reachable.

## Execute and check

- If the project runs builders through its own helper, use that helper. Otherwise bind the existing database or transaction with `RunWith`. Use `QueryContext(ctx)` for rows, `ScanContext(ctx, &value)` for one value, or `ExecContext(ctx)` for a write. `RunWith` accepts `*sql.DB` and `*sql.Tx` but not `*sql.Conn`. For a `*sql.Conn`, or when the application accepts SQL and arguments, check the error from `q.ToSql()` and pass `args...` separately. Never execute `DebugSqlizer` output.
- Test the SQL, argument order and relevant errors through `ToSql()`. `Limit` and `Offset` render as numbers in the SQL, not as arguments. Map keys in `Eq`, `SetMap` and `OnDuplicateKeyUpdate` render in alphabetical order, which sets the order of their arguments. For database semantics, use the project's integration tests on each target engine. Check which rows changed for joined writes.
- When migrating from Masterminds, replace `PlaceholderFormat` and numbered placeholders with plain `?` parameters. Rewrite UPDATE FROM as a join. Only SELECT supports `Offset`. Check collation before replacing `ILike` with `Like`.
