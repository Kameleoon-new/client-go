package conditions

import (
	"github.com/Kameleoon/client-go/v3/types"
	"golang.org/x/exp/constraints"
)

// NumberCondition is a condition which compares a number of a visitor with its value.
type NumberCondition[T constraints.Ordered] struct {
	conditionValue T
	operator       types.OperatorType
}

// newNumberCondition returns an error if the operator is not a comparison one.
func newNumberCondition[T constraints.Ordered](matchType string, value T) (NumberCondition[T], error) {
	operator, err := comparisonOperator(matchType)
	return NumberCondition[T]{conditionValue: value, operator: operator}, err
}

func (c *NumberCondition[T]) checkTargeting(value T) bool {
	targeted, _ := compare(c.operator, value, c.conditionValue)
	return targeted
}
