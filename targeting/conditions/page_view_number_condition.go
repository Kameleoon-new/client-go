package conditions

import (
	"github.com/Kameleoon/client-go/v3/types"
)

type PageViewNumberCondition struct {
	NumberCondition[int]
}

func NewPageViewNumberCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		PageCount *uint32 `json:"pageCount" required:"true"`
		MatchType *string `json:"matchType" required:"true"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	numberCondition, err := newNumberCondition(*model.MatchType, toInt(*model.PageCount))
	if err != nil {
		return nil, err
	}
	return &PageViewNumberCondition{NumberCondition: numberCondition}, nil
}

func (c *PageViewNumberCondition) Check(data *TargetingData) TargetingResult {
	count := 0
	data.Visitor.PageViewVisits().Enumerate(func(pvv types.PageViewVisit) bool {
		count += pvv.Count
		return true
	})
	return TargetingResultOf(c.checkTargeting(count))
}
