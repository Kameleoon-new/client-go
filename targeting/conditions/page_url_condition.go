package conditions

import (
	"github.com/Kameleoon/client-go/v3/types"
)

type PageUrlCondition struct {
	StringValueCondition
}

func NewPageUrlCondition(data []byte) (TargetingCondition, error) {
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
	return &PageUrlCondition{StringValueCondition: stringValueCondition}, nil
}

func (c *PageUrlCondition) Check(data *TargetingData) TargetingResult {
	var latest types.PageViewVisit
	data.Visitor.PageViewVisits().Enumerate(func(pvv types.PageViewVisit) bool {
		if (latest.PageView == nil) || (pvv.LastTimestamp > latest.LastTimestamp) {
			latest = pvv
		}
		return true
	})
	var url *string
	if latest.PageView != nil {
		value := latest.PageView.URL()
		url = &value
	}
	return c.checkTargeting(url)
}
