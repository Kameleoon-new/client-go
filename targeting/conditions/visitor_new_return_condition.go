package conditions

import (
	"errors"
)

const (
	visitorTypeNew    = "NEW"
	visitorTypeReturn = "RETURNING"
)

type VisitorNewReturnCondition struct {
	visitorType string
}

// NewVisitorNewReturnCondition returns an error if the visitor type is unknown.
func NewVisitorNewReturnCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		VisitorType *string `json:"visitorType" required:"true"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	switch visitorType := *model.VisitorType; visitorType {
	case visitorTypeNew, visitorTypeReturn:
		return &VisitorNewReturnCondition{visitorType: visitorType}, nil
	default:
		return nil, errors.New("unknown visitor type: " + visitorType)
	}
}

func (c *VisitorNewReturnCondition) Check(data *TargetingData) TargetingResult {
	visitCount := len(data.Visitor.VisitorVisits().PrevVisits())
	if c.visitorType == visitorTypeNew {
		return TargetingResultOf(visitCount == 0)
	}
	return TargetingResultOf(visitCount > 0)
}
