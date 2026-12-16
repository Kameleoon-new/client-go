package conditions

import (
	"errors"

	"github.com/Kameleoon/client-go/v3/types"
)

type TargetExperimentCondition struct {
	visitorScopeCondition
	experimentId int
	// nil if any variation of the experiment matches
	variationId *int
}

// NewTargetExperimentCondition returns an error if the variation match type is unknown, or it needs a variation
// which the condition does not have.
func NewTargetExperimentCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		visitorScopeModel
		ExperimentId       *uint32 `json:"experimentId" required:"true"`
		VariationId        *uint32 `json:"variationId"`
		VariationMatchType *string `json:"variationMatchType" required:"true"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	condition := &TargetExperimentCondition{
		visitorScopeCondition: newVisitorScopeCondition(model.visitorScopeModel, VisitScopeCurrentVisit),
		experimentId:          toInt(*model.ExperimentId),
	}
	switch variationMatchType := *model.VariationMatchType; types.OperatorType(variationMatchType) {
	case types.OperatorAny:
	case types.OperatorExact:
		if model.VariationId == nil {
			return nil, errors.New("an exact variation match needs a variation")
		}
		condition.variationId = optInt(model.VariationId)
	default:
		return nil, errors.New("unknown variation match type: " + variationMatchType)
	}
	return condition, nil
}

func (c *TargetExperimentCondition) Check(data *TargetingData) TargetingResult {
	variation := data.Visitor.Variations().Get(c.experimentId)
	if (variation == nil) || (variation.AssignmentTime().UnixMilli() < c.assignmentThresholdMillis(data)) {
		return TargetingResultNotTargeted
	}
	return TargetingResultOf((c.variationId == nil) || (variation.VariationId() == *c.variationId))
}
