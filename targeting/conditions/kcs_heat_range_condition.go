package conditions

type KcsHeatRangeCondition struct {
	goalId      int
	keyMomentId int
	lowerBound  float64
	upperBound  float64
}

func NewKcsHeatRangeCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		GoalId      *uint32  `json:"goalId" required:"true"`
		KeyMomentId *uint32  `json:"keyMomentId" required:"true"`
		LowerBound  *float64 `json:"lowerBound" required:"true"`
		UpperBound  *float64 `json:"upperBound" required:"true"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	return &KcsHeatRangeCondition{
		goalId:      toInt(*model.GoalId),
		keyMomentId: toInt(*model.KeyMomentId),
		lowerBound:  *model.LowerBound,
		upperBound:  *model.UpperBound,
	}, nil
}

func (c *KcsHeatRangeCondition) Check(data *TargetingData) TargetingResult {
	kcsHeat := data.Visitor.KcsHeat()
	if (kcsHeat == nil) || (kcsHeat.Values() == nil) {
		return TargetingResultNotTargeted
	}
	score, ok := kcsHeat.Values()[c.keyMomentId][c.goalId]
	return TargetingResultOf(ok && (score >= c.lowerBound) && (score <= c.upperBound))
}
