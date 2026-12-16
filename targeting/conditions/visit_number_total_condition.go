package conditions

type VisitNumberTotalCondition struct {
	NumberCondition[int]
}

func NewVisitNumberTotalCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		VisitCount *uint32 `json:"visitCount" required:"true"`
		MatchType  *string `json:"matchType" required:"true"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	numberCondition, err := newNumberCondition(*model.MatchType, toInt(*model.VisitCount))
	if err != nil {
		return nil, err
	}
	return &VisitNumberTotalCondition{NumberCondition: numberCondition}, nil
}

func (c *VisitNumberTotalCondition) Check(data *TargetingData) TargetingResult {
	// +1 for the current visit
	visitCount := len(data.Visitor.VisitorVisits().PrevVisits()) + 1
	return TargetingResultOf(c.checkTargeting(visitCount))
}
