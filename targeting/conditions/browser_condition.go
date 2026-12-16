package conditions

import (
	"math"

	"github.com/Kameleoon/client-go/v3/types"
	"github.com/Kameleoon/client-go/v3/utils"
)

type BrowserCondition struct {
	// nil for a browser which the SDK does not know: no visitor has it, so it does not match
	browserType *types.BrowserType
	hasVersion  bool
	// nil if the version is invalid: it is an error only if the versions are compared
	version *float32
	// The operator matters only with a version
	versionMatchType types.OperatorType
}

func NewBrowserCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		Browser          *string `json:"browser" required:"true"`
		Version          *string `json:"version"`
		VersionMatchType *string `json:"versionMatchType"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	condition := &BrowserCondition{browserType: parseBrowserType(*model.Browser), hasVersion: model.Version != nil}
	if condition.hasVersion {
		if version, ok := utils.ParseFloatVersion(*model.Version); ok {
			condition.version = &version
		}
		versionMatchType, err := optComparisonOperator(model.VersionMatchType)
		if err != nil {
			return nil, err
		}
		condition.versionMatchType = versionMatchType
	}
	return condition, nil
}

func parseBrowserType(browser string) *types.BrowserType {
	var browserType types.BrowserType
	switch types.BrowserConditionType(browser) {
	case types.BrowserConditionTypeChrome:
		browserType = types.BrowserTypeChrome
	case types.BrowserConditionTypeIE:
		browserType = types.BrowserTypeIE
	case types.BrowserConditionTypeFirefox:
		browserType = types.BrowserTypeFirefox
	case types.BrowserConditionTypeSafari:
		browserType = types.BrowserTypeSafari
	case types.BrowserConditionTypeOpera:
		browserType = types.BrowserTypeOpera
	case types.BrowserConditionTypeOther:
		browserType = types.BrowserTypeOther
	default:
		return nil
	}
	return &browserType
}

func (c *BrowserCondition) Check(data *TargetingData) TargetingResult {
	browser := data.Visitor.Browser()
	if (browser == nil) || (c.browserType == nil) || (browser.Type() != *c.browserType) {
		return TargetingResultNotTargeted
	}
	if !c.hasVersion {
		return TargetingResultTargeted
	}
	browserVersion := browser.Version()
	// A browser without a version does not match any version. Such a browser has the zero version
	if (browserVersion == 0) || math.IsNaN(float64(browserVersion)) {
		return TargetingResultNotTargeted
	}
	if c.version == nil {
		return TargetingResultUnsupported
	}
	targeted, _ := compare(c.versionMatchType, browserVersion, *c.version)
	return TargetingResultOf(targeted)
}
