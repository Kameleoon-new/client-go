package conditions

import (
	"strings"

	"github.com/Kameleoon/client-go/v3/types"
)

// StringValueCondition is a condition which compares a string of a visitor with its value.
type StringValueCondition struct {
	conditionValue string
	operator       types.OperatorType
	pattern        *lazyPattern
}

// newStringValueCondition returns an error if the operator is not a string one.
func newStringValueCondition(matchType string, value string) (StringValueCondition, error) {
	operator, err := stringComparisonOperator(matchType)
	return StringValueCondition{conditionValue: value, operator: operator, pattern: newLazyPattern(value)}, err
}

// checkTargeting is not targeted if the visitor has no value. It is unsupported if the value of the condition is
// needed as a regular expression and it is not a valid one.
func (c *StringValueCondition) checkTargeting(value *string) TargetingResult {
	if value == nil {
		return TargetingResultNotTargeted
	}
	switch c.operator {
	case types.OperatorExact:
		return TargetingResultOf(*value == c.conditionValue)
	case types.OperatorContains:
		return TargetingResultOf(strings.Contains(*value, c.conditionValue))
	default:
		compiled := c.pattern.get()
		if compiled == nil {
			return TargetingResultUnsupported
		}
		return TargetingResultOf(matchesEntireString(compiled, *value))
	}
}
