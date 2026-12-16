package conditions

import (
	"time"
)

type TimeElapsedSinceVisitCondition struct {
	NumberCondition[int64]
	isFirstVisit bool
}

func NewTimeElapsedSinceVisitCondition(isFirstVisit bool, data []byte) (TargetingCondition, error) {
	var model struct {
		CountInMillis *uint64 `json:"countInMillis" required:"true"`
		MatchType     *string `json:"matchType" required:"true"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	numberCondition, err := newNumberCondition(*model.MatchType, toInt64(*model.CountInMillis))
	if err != nil {
		return nil, err
	}
	return &TimeElapsedSinceVisitCondition{NumberCondition: numberCondition, isFirstVisit: isFirstVisit}, nil
}

func (c *TimeElapsedSinceVisitCondition) Check(data *TargetingData) TargetingResult {
	visitorVisits := data.Visitor.VisitorVisits()
	if visitorVisits == nil {
		return TargetingResultNotTargeted
	}
	prevVisits := visitorVisits.PrevVisits()
	prevVisitCount := len(prevVisits)
	if prevVisitCount == 0 {
		return TargetingResultNotTargeted
	}
	now := time.Now().UnixMilli()
	visitIndex := 0
	if c.isFirstVisit {
		visitIndex = prevVisitCount - 1
	}
	millisSinceVisit := now - prevVisits[visitIndex].TimeStarted()
	if millisSinceVisit < 0 {
		millisSinceVisit = 0
	}
	return TargetingResultOf(c.checkTargeting(millisSinceVisit))
}
