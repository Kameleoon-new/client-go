package conditions

import (
	"github.com/Kameleoon/client-go/v3/types"
	"github.com/Kameleoon/client-go/v3/utils"
)

const (
	minVisitorVisitCount = 2 // cur (1) + prev visits (1)
	maxVisitorVisitCount = 25
)

type VisitScope string

const (
	VisitScopeCurrentVisit VisitScope = "CURRENT_VISIT"
	VisitScopeVisitor      VisitScope = "VISITOR"
)

// visitorScopeCondition is a condition which takes into account only a part of the visits of a visitor.
type visitorScopeCondition struct {
	visitScope VisitScope
	visitCount int
}

// visitorScopeModel is the JSON fields of such a condition: it is embedded into the JSON model of the condition.
type visitorScopeModel struct {
	VisitScope *string `json:"visitScope"`
	VisitCount *uint32 `json:"visitCount"`
}

func newVisitorScopeCondition(model visitorScopeModel, defaultVisitScope VisitScope) visitorScopeCondition {
	condition := visitorScopeCondition{
		visitScope: parseVisitScope(model.VisitScope, defaultVisitScope),
		visitCount: maxVisitorVisitCount,
	}
	if model.VisitCount != nil {
		condition.visitCount = toInt(*model.VisitCount)
	}
	return condition
}

func parseVisitScope(value *string, defaultVisitScope VisitScope) VisitScope {
	if value != nil {
		switch *value {
		case string(VisitScopeCurrentVisit):
			return VisitScopeCurrentVisit
		case string(VisitScopeVisitor):
			return VisitScopeVisitor
		}
	}
	return defaultVisitScope
}

func (c *visitorScopeCondition) assignmentThresholdMillis(data *TargetingData) int64 {
	return c.assignmentThresholdMillisOfVisits(data.Visitor.VisitorVisits())
}

func (c *visitorScopeCondition) assignmentThresholdMillisOfVisits(visitorVisits *types.VisitorVisits) int64 {
	if visitorVisits == nil {
		return 0
	}
	prevVisits := visitorVisits.PrevVisits()
	if c.visitScope == VisitScopeCurrentVisit || c.visitCount < minVisitorVisitCount || len(prevVisits) == 0 {
		return visitorVisits.TimeStarted()
	}
	visitIndex := utils.Clamp(c.visitCount-minVisitorVisitCount, 0, len(prevVisits)-1)
	return prevVisits[visitIndex].TimeStarted()
}
