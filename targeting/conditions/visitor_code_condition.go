package conditions

type VisitorCodeCondition struct {
	StringValueCondition
}

func NewVisitorCodeCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		VisitorCode *string `json:"visitorCode" required:"true"`
		MatchType   *string `json:"matchType" required:"true"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	stringValueCondition, err := newStringValueCondition(*model.MatchType, *model.VisitorCode)
	if err != nil {
		return nil, err
	}
	return &VisitorCodeCondition{StringValueCondition: stringValueCondition}, nil
}

func (c *VisitorCodeCondition) Check(data *TargetingData) TargetingResult {
	return c.checkTargeting(&data.VisitorCode)
}
