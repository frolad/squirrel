package squirrel_test

import (
	"testing"

	"github.com/frolad/squirrel"
)

func TestWithRollup(t *testing.T) {
	base := squirrel.Select("country", "city", "SUM(total)").From("orders").GroupBy("country")
	query := base.WithRollup().GroupBy("city").Having("SUM(total) > ?", 15).
		OrderBy("country").Limit(5)
	checkSQL(t, query, "SELECT country, city, SUM(total) FROM orders "+
		"GROUP BY country, city WITH ROLLUP HAVING SUM(total) > ? ORDER BY country LIMIT 5", 15)
	checkSQL(t, base, "SELECT country, city, SUM(total) FROM orders GROUP BY country")
	checkSQL(t, query.SetOp(squirrel.UnionAll, squirrel.Select("NULL", "NULL", "0")),
		"( SELECT country, city, SUM(total) FROM orders GROUP BY country, city WITH ROLLUP "+
			"HAVING SUM(total) > ? ORDER BY country LIMIT 5 ) UNION ALL SELECT NULL, NULL, 0", 15)
}

func TestWithRollupRequiresGroupBy(t *testing.T) {
	if _, _, err := squirrel.Select("SUM(total)").From("orders").WithRollup().ToSql(); err == nil {
		t.Fatal("accepted WITH ROLLUP without a GROUP BY")
	}
}
