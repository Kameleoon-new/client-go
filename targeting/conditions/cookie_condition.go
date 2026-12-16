package conditions

import (
	"errors"
	"strings"

	"github.com/Kameleoon/client-go/v3/types"
)

// cookieNameOptional is a name operator only: it selects a cookie of any name.
const cookieNameOptional types.OperatorType = "OPTIONAL"

type CookieCondition struct {
	// Empty for `OPTIONAL`, which does not read the name
	name          string
	nameMatchType types.OperatorType
	namePattern   *lazyPattern
	// nil matches any value
	value          *string
	valueMatchType types.OperatorType
	valuePattern   *lazyPattern
}

func NewCookieCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		Name           *string `json:"name"`
		NameMatchType  *string `json:"nameMatchType" required:"true"`
		Value          *string `json:"value"`
		ValueMatchType *string `json:"valueMatchType" required:"true"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	nameOperator, err := cookieNameOperator(*model.NameMatchType)
	if err != nil {
		return nil, err
	}
	var name string
	if nameOperator != cookieNameOptional {
		if model.Name == nil {
			return nil, errors.New("missing field 'name'")
		}
		name = *model.Name
	}
	valueOperator, err := stringComparisonOperator(*model.ValueMatchType)
	if err != nil {
		return nil, err
	}
	condition := &CookieCondition{
		name:           name,
		nameMatchType:  nameOperator,
		namePattern:    newLazyPattern(name),
		value:          model.Value,
		valueMatchType: valueOperator,
	}
	if model.Value != nil {
		condition.valuePattern = newLazyPattern(*model.Value)
	}
	return condition, nil
}

// cookieNameOperator returns an error if it is neither `OPTIONAL` nor a string operator.
func cookieNameOperator(raw string) (types.OperatorType, error) {
	if raw == string(cookieNameOptional) {
		return cookieNameOptional, nil
	}
	return stringComparisonOperator(raw)
}

// selectValues returns false if the name of the condition is needed as a regular expression and it is not a valid
// one.
func (c *CookieCondition) selectValues(cookie *types.Cookie) ([]string, bool) {
	var values []string
	cookies := cookie.Cookies()
	switch c.nameMatchType {
	case cookieNameOptional:
		for _, cookieValue := range cookies {
			values = append(values, cookieValue)
		}
	case types.OperatorExact:
		if cookieValue, ok := cookies[c.name]; ok {
			values = append(values, cookieValue)
		}
	case types.OperatorContains:
		for cookieName, cookieValue := range cookies {
			if strings.Contains(cookieName, c.name) {
				values = append(values, cookieValue)
			}
		}
	default:
		pattern := c.namePattern.get()
		if pattern == nil {
			return nil, false
		}
		for cookieName, cookieValue := range cookies {
			if matchesEntireString(pattern, cookieName) {
				values = append(values, cookieValue)
			}
		}
	}
	return values, true
}

// checkValues is called with values which are not empty.
func (c *CookieCondition) checkValues(values []string) TargetingResult {
	if c.value == nil {
		return TargetingResultTargeted
	}
	value := *c.value
	switch c.valueMatchType {
	case types.OperatorExact:
		return TargetingResultOf(anyValue(values, func(v string) bool { return v == value }))
	case types.OperatorContains:
		return TargetingResultOf(anyValue(values, func(v string) bool { return strings.Contains(v, value) }))
	default:
		pattern := c.valuePattern.get()
		if pattern == nil {
			return TargetingResultUnsupported
		}
		return TargetingResultOf(anyValue(values, func(v string) bool { return matchesEntireString(pattern, v) }))
	}
}

func (c *CookieCondition) Check(data *TargetingData) TargetingResult {
	cookie := data.Visitor.Cookie()
	// A visitor without cookies does not match any name, so the name of the condition is not read
	if (cookie == nil) || (len(cookie.Cookies()) == 0) {
		return TargetingResultNotTargeted
	}
	values, ok := c.selectValues(cookie)
	if !ok {
		return TargetingResultUnsupported
	}
	// A visitor without such a cookie does not match any value
	if len(values) == 0 {
		return TargetingResultNotTargeted
	}
	return c.checkValues(values)
}

func anyValue(values []string, predicate func(string) bool) bool {
	for _, value := range values {
		if predicate(value) {
			return true
		}
	}
	return false
}
