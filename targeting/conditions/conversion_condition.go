package conditions

import (
	"github.com/Kameleoon/client-go/v3/types"
)

type ConversionCondition struct {
	visitorScopeCondition
	// nil if a conversion of any goal matches
	goalId *int
}

func NewConversionCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		visitorScopeModel
		GoalId *uint32 `json:"goalId"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	return &ConversionCondition{
		visitorScopeCondition: newVisitorScopeCondition(model.visitorScopeModel, VisitScopeVisitor),
		goalId:                optInt(model.GoalId),
	}, nil
}

func (c *ConversionCondition) Check(data *TargetingData) TargetingResult {
	threshold := c.assignmentThresholdMillis(data)
	targeted := false
	data.Visitor.Conversions().Enumerate(func(conversion *types.Conversion) bool {
		targeted = ((c.goalId == nil) || (*c.goalId == conversion.GoalId())) &&
			(conversion.AssignmentTime().UnixMilli() >= threshold)
		return !targeted
	})
	return TargetingResultOf(targeted)
}
