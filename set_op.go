package squirrel

import "github.com/lann/builder"

// SetOperator selects how [SelectBuilder.SetOp] combines rows from two queries.
// The All variants preserve duplicate counts according to the operation.
type SetOperator uint8

const (
	Union SetOperator = iota + 1
	UnionAll
	Intersect
	IntersectAll
	Except
	ExceptAll
)

type setOperation struct {
	leftTail selectTail
	operator SetOperator
	right    SelectBuilder
}

var setOperators = [...]string{
	Union: "UNION", UnionAll: "UNION ALL",
	Intersect: "INTERSECT", IntersectAll: "INTERSECT ALL",
	Except: "EXCEPT", ExceptAll: "EXCEPT ALL",
}

// SetOp combines two SELECTs using a [SetOperator]. Chained operations
// are grouped in call order, including when mixing UNION and INTERSECT.
// ORDER BY, LIMIT, and OFFSET added before SetOp apply to that operand.
// Add them after SetOp to apply them to the combined result.
//
//	Select("id").From("users").SetOp(UnionAll, Select("id").From("guests")).Limit(10)
func (b SelectBuilder) SetOp(op SetOperator, other SelectBuilder) SelectBuilder {
	if op == 0 || int(op) >= len(setOperators) {
		return b.SuffixExpr(sqlError("invalid set operator"))
	}
	// Move existing ordering, pagination and suffixes into the left operand.
	var tail selectTail
	order, _ := builder.Get(b, "OrderByParts")
	tail.OrderByParts, _ = order.([]Sqlizer)
	limit, _ := builder.Get(b, "Limit")
	tail.Limit, _ = limit.(string)
	offset, _ := builder.Get(b, "Offset")
	tail.Offset, _ = offset.(string)
	suffixes, _ := builder.Get(b, "Suffixes")
	tail.Suffixes, _ = suffixes.([]Sqlizer)
	if tail.hasTail() {
		for _, key := range []string{"OrderByParts", "Limit", "Offset", "Suffixes"} {
			b = builder.Delete(b, key).(SelectBuilder)
		}
	}
	return builder.Append(b, "SetOps", setOperation{operator: op, right: other, leftTail: tail}).(SelectBuilder)
}

// INTERSECT binds more tightly than UNION and EXCEPT.
func (op setOperation) groupLeft(index int) bool {
	return op.leftTail.hasTail() || index > 0 && (op.operator == Intersect || op.operator == IntersectAll)
}
