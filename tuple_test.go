package squirrel_test

import (
	"testing"
	"time"

	"github.com/frolad/squirrel"
)

func TestTupleIn(t *testing.T) {
	type userID int64
	query := squirrel.Select("id").From("memberships").
		Where("team_id = ?", 7).
		Where(squirrel.TupleIn([2]string{"user_id", "role"},
			squirrel.Tuple2(userID(1), "owner"),
			squirrel.Tuple2(userID(2), "member"),
		)).Where("active = ?", true)

	checkSQL(t, query, "SELECT id FROM memberships WHERE team_id = ? AND "+
		"(user_id, role) IN ((?,?),(?,?)) AND active = ?", 7, userID(1), "owner", userID(2), "member", true)
}

func TestTupleInRejectsMissingColumn(t *testing.T) {
	predicate := squirrel.TupleIn([2]string{"user_id"}, squirrel.Tuple2(1, "owner"))
	if _, _, err := predicate.ToSql(); err == nil {
		t.Fatal("accepted an empty second column")
	}
}

func TestTupleInBindsNamedScalars(t *testing.T) {
	when := time.Unix(10, 0).UTC()
	predicate := squirrel.TupleIn([3]string{"role", "digest", "created_at"},
		squirrel.Tuple3(roleName("admin"), []byte{1, 2}, when),
	)
	checkSQL(t, predicate, "(role, digest, created_at) IN ((?,?,?))", roleName("admin"), []byte{1, 2}, when)
}

func TestTupleInEmptyList(t *testing.T) {
	var members []squirrel.Row2[int, string]
	query := squirrel.Select("id").From("memberships").
		Where(squirrel.TupleIn([2]string{"user_id", "role"}, members...))
	checkSQL(t, query, "SELECT id FROM memberships WHERE (1=0)")
}

func TestTupleInEightColumns(t *testing.T) {
	columns := [8]string{"team_id", "user_id", "role", "level", "weight", "active", "region", "revision"}
	row := squirrel.Tuple8(1, 7, "admin", int16(2), 0.5, true, "us", uint64(4))
	checkSQL(t, squirrel.TupleIn(columns, row),
		"(team_id, user_id, role, level, weight, active, region, revision) IN ((?,?,?,?,?,?,?,?))",
		1, 7, "admin", int16(2), 0.5, true, "us", uint64(4))
}

func TestTupleInNilPointer(t *testing.T) {
	row := squirrel.Tuple2(1, "Ada")
	for name, rows := range map[string][]*squirrel.Row2[int, string]{
		"first": {nil, &row},
		"later": {&row, nil},
	} {
		t.Run(name, func(t *testing.T) {
			checkNilTuple(t, func() squirrel.Sqlizer {
				return squirrel.TupleIn([2]string{"id", "name"}, rows...)
			})
		})
	}
}

func TestTupleInPointers(t *testing.T) {
	first := squirrel.Tuple2(1, "Ada")
	second := squirrel.Tuple2(2, "Lin")
	predicate := squirrel.TupleIn([2]string{"id", "name"}, &first, &second)
	checkSQL(t, predicate, "(id, name) IN ((?,?),(?,?))", 1, "Ada", 2, "Lin")
}

func checkNilTuple(t *testing.T, build func() squirrel.Sqlizer) {
	t.Helper()
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("nil tuple panicked instead of returning a ToSql error: %v", p)
		}
	}()
	if _, _, err := build().ToSql(); err == nil {
		t.Fatal("accepted a nil tuple")
	}
}
