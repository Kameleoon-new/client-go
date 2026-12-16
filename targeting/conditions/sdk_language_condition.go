package conditions

import (
	"github.com/Kameleoon/client-go/v3/types"
	"github.com/Kameleoon/client-go/v3/utils"
)

type SdkLanguageCondition struct {
	sdkLanguage string
	hasVersion  bool
	// nil if the version is invalid: it is an error only if the versions are compared
	sdkVersion *utils.Version
	// The operator matters only with a version
	versionMatchType types.OperatorType
}

func NewSdkLanguageCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		SdkLanguage      *string `json:"sdkLanguage" required:"true"`
		Version          *string `json:"version"`
		VersionMatchType *string `json:"versionMatchType"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	condition := &SdkLanguageCondition{sdkLanguage: *model.SdkLanguage, hasVersion: model.Version != nil}
	if condition.hasVersion {
		condition.sdkVersion = utils.TryParseVersion(*model.Version)
		versionMatchType, err := optComparisonOperator(model.VersionMatchType)
		if err != nil {
			return nil, err
		}
		condition.versionMatchType = versionMatchType
	}
	return condition, nil
}

func (c *SdkLanguageCondition) Check(data *TargetingData) TargetingResult {
	if c.sdkLanguage != data.SdkName {
		return TargetingResultNotTargeted
	}
	if !c.hasVersion {
		return TargetingResultTargeted
	}
	// An SDK whose version could not be read does not match any version
	if data.SdkVersion == nil {
		return TargetingResultNotTargeted
	}
	if c.sdkVersion == nil {
		return TargetingResultUnsupported
	}
	return TargetingResultOf(compareVersions(c.versionMatchType, data.SdkVersion, c.sdkVersion))
}
