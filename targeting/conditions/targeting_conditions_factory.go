package conditions

import (
	"errors"

	"github.com/Kameleoon/client-go/v3/types"
)

// NewTargetingCondition creates a condition of a targeting tree.
//
// It returns an error if the condition cannot be read: a field is missing or has a wrong JSON type, or the type,
// an operator or a value of the condition is not supported.
func NewTargetingCondition(targetingType string, data []byte) (TargetingCondition, error) {
	switch types.TargetingType(targetingType) {
	case types.TargetingCustomDatum:
		return NewCustomDatum(data)
	case types.TargetingTargetFeatureFlag:
		return NewTargetFeatureFlagCondition(data)
	case types.TargetingTargetExperiment:
		return NewTargetExperimentCondition(data)
	case types.TargetingTargetPersonalization:
		return NewTargetPersonalizationCondition(data)
	case types.TargetingExclusiveExperiment:
		return NewExclusiveExperimentCondition(data)
	case types.TargetingBrowser:
		return NewBrowserCondition(data)
	case types.TargetingDeviceType:
		return NewDeviceCondition(data)
	case types.TargetingVisitorCode:
		return NewVisitorCodeCondition(data)
	case types.TargetingSDKLanguage:
		return NewSdkLanguageCondition(data)
	case types.TargetingPageTitle:
		return NewPageTitleCondition(data)
	case types.TargetingPageUrl:
		return NewPageUrlCondition(data)
	case types.TargetingPageViews:
		return NewPageViewNumberCondition(data)
	case types.TargetingPreviousPage:
		return NewPreviousPageCondition(data)
	case types.TargetingConversions:
		return NewConversionCondition(data)
	case types.TargetingCookie:
		return NewCookieCondition(data)
	case types.TargetingOperatingSystem:
		return NewOperatingSystemCondition(data)
	case types.TargetingGeolocation:
		return NewGeolocationCondition(data)
	case types.TargetingSegment:
		return NewSegmentCondition(data)
	case types.TargetingFirstVisit:
		return NewTimeElapsedSinceVisitCondition(true, data)
	case types.TargetingLastVisit:
		return NewTimeElapsedSinceVisitCondition(false, data)
	case types.TargetingVisits:
		return NewVisitNumberTotalCondition(data)
	case types.TargetingSameDayVisits:
		return NewVisitNumberTodayCondition(data)
	case types.TargetingNewVisitors:
		return NewVisitorNewReturnCondition(data)
	case types.TargetingHeatSlice:
		return NewKcsHeatRangeCondition(data)
	case types.TargetingApplicationVersion:
		return NewVersionCondition(data)
	default:
		// A targeting type which this SDK version does not know
		return nil, errors.New("unknown targeting type: " + targetingType)
	}
}
