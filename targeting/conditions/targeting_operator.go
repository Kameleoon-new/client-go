package conditions

import (
	"errors"

	"github.com/Kameleoon/client-go/v3/types"
	"github.com/Kameleoon/client-go/v3/utils"
	"golang.org/x/exp/constraints"
)

// The name is taken as it is, without changing the letter case. Group operators are parsed separately.
func parseTargetingOperator(raw string) types.OperatorType {
	return types.OperatorType(raw)
}

// compare checks `value <operator> conditionValue`.
//
// isComparison is false if the operator is not a comparison one; the result is false then.
// A NaN value never matches.
func compare[T constraints.Ordered](
	operator types.OperatorType, value T, conditionValue T,
) (targeted bool, isComparison bool) {
	switch operator {
	case types.OperatorLower:
		return value < conditionValue, true
	case types.OperatorGreater:
		return value > conditionValue, true
	case types.OperatorEqual:
		return value == conditionValue, true
	case types.OperatorLowerOrEqual:
		return value <= conditionValue, true
	case types.OperatorGreaterOrEqual:
		return value >= conditionValue, true
	default:
		return false, false
	}
}

func isComparison(operator types.OperatorType) bool {
	switch operator {
	case types.OperatorLower, types.OperatorGreater, types.OperatorEqual,
		types.OperatorLowerOrEqual, types.OperatorGreaterOrEqual:
		return true
	default:
		return false
	}
}

// comparisonOperator returns an error if it is not a comparison operator.
func comparisonOperator(raw string) (types.OperatorType, error) {
	operator := parseTargetingOperator(raw)
	if !isComparison(operator) {
		return operator, errors.New("not a comparison operator: " + raw)
	}
	return operator, nil
}

// optComparisonOperator does the same as comparisonOperator: a missing operator is not a comparison one.
func optComparisonOperator(raw *string) (types.OperatorType, error) {
	if raw == nil {
		return "", errors.New("not a comparison operator: null")
	}
	return comparisonOperator(*raw)
}

// stringComparisonOperator returns an error if it is not a string operator.
func stringComparisonOperator(raw string) (types.OperatorType, error) {
	operator := parseTargetingOperator(raw)
	if !isStringComparison(operator) {
		return operator, errors.New("not a string operator: " + raw)
	}
	return operator, nil
}

func isStringComparison(operator types.OperatorType) bool {
	switch operator {
	case types.OperatorExact, types.OperatorContains, types.OperatorRegExp:
		return true
	default:
		return false
	}
}

// compareVersions checks `version <operator> conditionVersion`.
//
// The result is false if the operator is not a comparison one.
func compareVersions(operator types.OperatorType, version *utils.Version, conditionVersion *utils.Version) bool {
	// The sign of comparing the versions is compared with zero
	targeted, _ := compare(operator, version.CompareTo(conditionVersion), 0)
	return targeted
}
