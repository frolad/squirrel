package squirrel_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTupleCompileErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		call string
		want string
	}{
		{"slice", `squirrel.Tuple2(7, []int{1, 2})`, "does not satisfy"},
		{"struct", `squirrel.Tuple2(7, struct{}{})`, "does not satisfy"},
		{"map", `squirrel.Tuple2(7, map[string]int{})`, "does not satisfy"},
		{"any", `squirrel.Tuple2(7, any(1))`, "does not satisfy"},
		{"mixed rows", `squirrel.TupleIn(cols, squirrel.Tuple2(7, "admin"), squirrel.Tuple2(8, 10))`, "does not match"},
		{"extra column", `squirrel.TupleIn([3]string{"user_id", "role", "team"}, squirrel.Tuple2(7, "admin"))`, "does not satisfy"},
		{"extra value", `squirrel.TupleIn(cols, squirrel.Tuple3(7, "admin", 8))`, "does not satisfy"},
		{"list of slices", `squirrel.InList("id", []int{7, 9})`, "does not satisfy"},
		{"untyped exclusion", `squirrel.NotInList("role", any("guest"))`, "does not satisfy"},
		{"mixed inferred list", `squirrel.InList("id", 1, "two")`, "mismatched types"},
		{"mixed list", `squirrel.InList[any]("id", 7, "nine")`, "does not satisfy"},
		{"mixed bounds", `squirrel.BetweenValues("age", 18, "old")`, "mismatched types"},
		{"non-scalar bounds", `squirrel.NotBetweenValues("id", []int{1}, []int{2})`, "does not satisfy"},
		{"mixed row widths", `squirrel.ValuesRows(squirrel.Tuple2(7, "a"), squirrel.Tuple3(8, "b", 2))`, "does not match"},
		{"mixed row values", `squirrel.ValuesRows(squirrel.Tuple2(7, "a"), squirrel.Tuple2(8, 9))`, "does not match"},
		{"untyped chained arguments", `squirrel.ValuesRows(squirrel.Tuple2(1, "Ada")).Row(2, 3)`, "too many arguments"},
		{"chained column type", `squirrel.ValuesRows(squirrel.Tuple2(1, "Ada")).Row(squirrel.Tuple2(2, 3))`, "cannot use"},
		{"chained width", `squirrel.ValuesRows(squirrel.Tuple2(1, "Ada")).Row(squirrel.Tuple2(2, "Lin")).Row(squirrel.Tuple3(3, "Mo", true))`, "cannot use"},
		{"scalar rows", `squirrel.ValuesRows(1, 2)`, "cannot infer"},
		{"untyped row", `squirrel.TupleIn(cols, []any{7, "admin"})`, "does not satisfy"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := `package check
import "github.com/frolad/squirrel"
var cols = [2]string{"user_id", "role"}
var _ = ` + tc.call
			file := filepath.Join(t.TempDir(), "check.go")
			if err := os.WriteFile(file, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			out, err := exec.CommandContext(ctx, "go", "build", file).CombinedOutput()
			if err == nil || !strings.Contains(string(out), tc.want) {
				t.Fatalf("expected a compiler error containing %q for %s, got %v\n%s", tc.want, tc.call, err, out)
			}
		})
	}
}
