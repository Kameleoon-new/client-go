package conditions

import (
	"github.com/Kameleoon/client-go/v3/types"
)

type PageTitleCondition struct {
	StringValueCondition
}

func NewPageTitleCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		Title     *string `json:"title" required:"true"`
		MatchType *string `json:"matchType" required:"true"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	stringValueCondition, err := newStringValueCondition(*model.MatchType, *model.Title)
	if err != nil {
		return nil, err
	}
	return &PageTitleCondition{StringValueCondition: stringValueCondition}, nil
}

func (c *PageTitleCondition) Check(data *TargetingData) TargetingResult {
	var latest types.PageViewVisit
	data.Visitor.PageViewVisits().Enumerate(func(pvv types.PageViewVisit) bool {
		if (latest.PageView == nil) || (pvv.LastTimestamp > latest.LastTimestamp) {
			latest = pvv
		}
		return true
	})
	var title *string
	// A page view without a title has the empty one
	if (latest.PageView != nil) && (latest.PageView.Title() != "") {
		value := latest.PageView.Title()
		title = &value
	}
	return c.checkTargeting(title)
}
