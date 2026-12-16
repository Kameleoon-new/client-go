package targeting

import (
	"encoding/json"
	"strconv"

	"github.com/Kameleoon/client-go/v3/logging"
	"github.com/Kameleoon/client-go/v3/targeting/conditions"
)

type ConditionWrapper struct {
	// Only names the condition in log messages
	id        *uint32
	inverted  bool
	condition conditions.TargetingCondition
}

func (w *ConditionWrapper) Check(data *conditions.TargetingData) conditions.TargetingResult {
	result := w.condition.Check(data)
	if result == conditions.TargetingResultUnsupported {
		logging.Error(
			"Targeting condition " + w.name() +
				" is unsupported: it has a value or a reference which cannot be used",
		)
	}
	if w.inverted {
		result = result.Inverted()
	}
	logging.Debug(func() string {
		return "Targeting condition " + w.name() + " is " + result.String() + " for '" + data.VisitorCode +
			"' visitor"
	})
	return result
}

// newConditionWrapper reads a condition of the given type. The tree has already split the node into its fields, so
// `id` and `isInclude` are taken from them, and the JSON of the node is decoded only once more, by the condition.
//
// It returns an error if the condition cannot be read: a field is missing or has a wrong JSON type, or the type,
// an operator or a value of the condition is not supported.
func newConditionWrapper(
	targetingType string, fields targetingTreeNodeFields, data json.RawMessage,
) (*ConditionWrapper, error) {
	// `null` is the same as a missing field: the condition has no id, and it is included
	id, err := optNodeField[uint32](fields, idKey)
	if err != nil {
		return nil, err
	}
	isInclude, err := optNodeField[bool](fields, isIncludeKey)
	if err != nil {
		return nil, err
	}
	condition, err := conditions.NewTargetingCondition(targetingType, data)
	if err != nil {
		return nil, err
	}
	inverted := (isInclude != nil) && !*isInclude
	return &ConditionWrapper{id: id, inverted: inverted, condition: condition}, nil
}

func (w *ConditionWrapper) name() string {
	if w.id != nil {
		return strconv.FormatUint(uint64(*w.id), 10)
	}
	return "without id"
}
