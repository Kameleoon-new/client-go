package conditions

import (
	"time"
)

type VisitNumberTodayCondition struct {
	NumberCondition[int]
}

func NewVisitNumberTodayCondition(data []byte) (TargetingCondition, error) {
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
	return &VisitNumberTodayCondition{NumberCondition: numberCondition}, nil
}

func (c *VisitNumberTodayCondition) Check(data *TargetingData) TargetingResult {
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).UnixMilli()
	prevVisits := data.Visitor.VisitorVisits().PrevVisits()
	numberOfVisitsToday := 0
	for (numberOfVisitsToday < len(prevVisits)) && (prevVisits[numberOfVisitsToday].TimeStarted() >= startOfDay) {
		numberOfVisitsToday++
	}
	if data.Visitor.TimeStarted().UnixMilli() >= startOfDay {
		numberOfVisitsToday++
	}
	return TargetingResultOf(c.checkTargeting(numberOfVisitsToday))
}
