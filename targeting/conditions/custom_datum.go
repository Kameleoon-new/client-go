package conditions

import (
	"errors"
	"strconv"
	"strings"
	"sync"

	"github.com/Kameleoon/client-go/v3/logging"
	"github.com/Kameleoon/client-go/v3/types"
	"github.com/Kameleoon/client-go/v3/utils"
)

type CustomDatum struct {
	index    int
	operator types.OperatorType
	// nil if the condition has no value
	value        *string
	valuePattern *lazyPattern
	// The values are parsed from the value on the first use. A condition may be checked from several goroutines
	// at once, so sync.Once guards them
	valueMatchesOnce sync.Once
	// nil if the value is not a valid list
	valueMatches []string
}

// NewCustomDatum returns an error if the index is not a non-negative integer, or the operator is not supported.
func NewCustomDatum(data []byte) (TargetingCondition, error) {
	var model struct {
		CustomDataIndex *string `json:"customDataIndex" required:"true"`
		ValueMatchType  *string `json:"valueMatchType" required:"true"`
		Value           *string `json:"value"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	index, err := parseCustomDataIndex(*model.CustomDataIndex)
	if err != nil {
		return nil, err
	}
	operator, err := parseCustomDatumOperator(*model.ValueMatchType)
	if err != nil {
		return nil, err
	}
	return newCustomDatum(index, operator, model.Value), nil
}

func newCustomDatum(index int, operator types.OperatorType, value *string) *CustomDatum {
	customDatum := &CustomDatum{index: index, operator: operator, value: value}
	if value != nil {
		customDatum.valuePattern = newLazyPattern(*value)
	}
	return customDatum
}

func parseCustomDataIndex(raw string) (int, error) {
	index, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, errors.New("custom data index is not a number: " + raw)
	}
	if index < 0 {
		return 0, errors.New("negative custom data index: " + raw)
	}
	return int(index), nil
}

func parseCustomDatumOperator(raw string) (types.OperatorType, error) {
	operator := parseTargetingOperator(raw)
	if isComparison(operator) || isStringComparison(operator) {
		return operator, nil
	}
	switch operator {
	case types.OperatorUndefined, types.OperatorIsTrue, types.OperatorIsFalse, types.OperatorIsAmongValues:
		return operator, nil
	default:
		return operator, errors.New("unsupported operator of a custom data condition: " + raw)
	}
}

func (c *CustomDatum) Check(data *TargetingData) TargetingResult {
	customData := data.Visitor.CustomData().Get(c.index)
	if customData == nil {
		// A visitor without the custom data does not match any value, so the value is not read
		return TargetingResultOf(c.operator == types.OperatorUndefined)
	}
	return c.checkTargeting(customData.Values())
}

// checkTargeting checks the values of the custom data which the visitor has. It is unsupported if the value of the
// condition is needed and it is missing or invalid.
func (c *CustomDatum) checkTargeting(values []string) TargetingResult {
	// Custom data without values does not match any value, so the value of the condition is not read
	if len(values) == 0 {
		return TargetingResultNotTargeted
	}
	if isComparison(c.operator) {
		return c.checkNumberValues(values)
	}
	switch c.operator {
	case types.OperatorUndefined:
		// The custom data is defined, so the condition is not met
		return TargetingResultNotTargeted
	case types.OperatorIsTrue, types.OperatorIsFalse:
		return TargetingResultOf(c.checkBooleanValues(values))
	}
	// The other operators need the value
	if c.value == nil {
		logging.Error("Missing value for CustomDatum")
		return TargetingResultUnsupported
	}
	if c.operator == types.OperatorIsAmongValues {
		return c.checkAmongValues(*c.value, values)
	}
	return c.checkStringValues(*c.value, values)
}

func (c *CustomDatum) checkNumberValues(values []string) TargetingResult {
	// A non-numeric value is skipped, so it does not hide the other values.
	// The values are parsed one by one, only until a number matches
	next := 0
	nextNumber := func() (float64, bool) {
		for next < len(values) {
			number, ok := parseNumber(values[next])
			next++
			if ok {
				return number, true
			}
		}
		return 0, false
	}
	number, hasNumber := nextNumber()
	// Without a number the visitor does not match any value, so the value of the condition is not read
	if !hasNumber {
		return TargetingResultNotTargeted
	}
	if c.value == nil {
		logging.Error("Missing value for CustomDatum")
		return TargetingResultUnsupported
	}
	conditionNumber, ok := parseNumber(*c.value)
	if !ok {
		logging.Error("Invalid value for CustomDatum: %s", *c.value)
		return TargetingResultUnsupported
	}
	// NaN never matches, and -0.0 is equal to 0.0
	for ; hasNumber; number, hasNumber = nextNumber() {
		if targeted, _ := compare(c.operator, number, conditionNumber); targeted {
			return TargetingResultTargeted
		}
	}
	return TargetingResultNotTargeted
}

func (c *CustomDatum) checkStringValues(conditionValue string, values []string) TargetingResult {
	switch c.operator {
	case types.OperatorExact:
		return TargetingResultOf(anyValue(values, func(v string) bool { return v == conditionValue }))
	case types.OperatorContains:
		return TargetingResultOf(anyValue(values, func(v string) bool { return strings.Contains(v, conditionValue) }))
	default:
		pattern := c.valuePattern.get()
		if pattern == nil {
			return TargetingResultUnsupported
		}
		return TargetingResultOf(anyValue(values, func(v string) bool { return matchesEntireString(pattern, v) }))
	}
}

func (c *CustomDatum) checkBooleanValues(values []string) bool {
	// The name of the operator is `TRUE` or `FALSE`
	return anyValue(values, func(v string) bool { return strings.EqualFold(string(c.operator), v) })
}

func (c *CustomDatum) checkAmongValues(conditionValues string, values []string) TargetingResult {
	c.valueMatchesOnce.Do(func() {
		matches, ok := utils.ReadStrings(conditionValues)
		if !ok {
			logging.Error("Failed to parse matches %s for CustomDatum", conditionValues)
			return
		}
		// An empty list is a valid one: it is not nil
		c.valueMatches = matches
	})
	if c.valueMatches == nil {
		return TargetingResultUnsupported
	}
	return TargetingResultOf(anyValue(values, func(v string) bool { return utils.SliceContains(c.valueMatches, v) }))
}

func parseNumber(value string) (float64, bool) {
	number, err := strconv.ParseFloat(value, 64)
	return number, err == nil
}
