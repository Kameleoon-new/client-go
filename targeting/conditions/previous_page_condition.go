package conditions

import (
	"github.com/Kameleoon/client-go/v3/types"
)

type PreviousPageCondition struct {
	StringValueCondition
}

func NewPreviousPageCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		Url       *string `json:"url" required:"true"`
		MatchType *string `json:"matchType" required:"true"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	stringValueCondition, err := newStringValueCondition(*model.MatchType, *model.Url)
	if err != nil {
		return nil, err
	}
	return &PreviousPageCondition{StringValueCondition: stringValueCondition}, nil
}

func (c *PreviousPageCondition) Check(data *TargetingData) TargetingResult {
	var mostRecentVisit, secondMostRecentVisit types.PageViewVisit
	data.Visitor.PageViewVisits().Enumerate(func(pvv types.PageViewVisit) bool {
		if (mostRecentVisit.PageView == nil) || (pvv.LastTimestamp > mostRecentVisit.LastTimestamp) {
			secondMostRecentVisit = mostRecentVisit
			mostRecentVisit = pvv
		} else if (secondMostRecentVisit.PageView == nil) ||
			(pvv.LastTimestamp > secondMostRecentVisit.LastTimestamp) {
			secondMostRecentVisit = pvv
		}
		return true
	})
	var url *string
	if secondMostRecentVisit.PageView != nil {
		value := secondMostRecentVisit.PageView.URL()
		url = &value
	}
	return c.checkTargeting(url)
}
