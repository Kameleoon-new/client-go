package conditions

type TargetPersonalizationCondition struct {
	visitorScopeCondition
	personalizationId int
}

func NewTargetPersonalizationCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		visitorScopeModel
		PersonalizationId *uint32 `json:"personalizationId" required:"true"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	return &TargetPersonalizationCondition{
		visitorScopeCondition: newVisitorScopeCondition(model.visitorScopeModel, VisitScopeCurrentVisit),
		personalizationId:     toInt(*model.PersonalizationId),
	}, nil
}

func (c *TargetPersonalizationCondition) Check(data *TargetingData) TargetingResult {
	personalization := data.Visitor.Personalizations().Get(c.personalizationId)
	if personalization == nil {
		return TargetingResultNotTargeted
	}
	threshold := c.assignmentThresholdMillis(data)
	return TargetingResultOf(personalization.AssignmentTime().UnixMilli() >= threshold)
}
