package types

type BrowserConditionType string

const (
	BrowserConditionTypeChrome  BrowserConditionType = "CHROME"
	BrowserConditionTypeIE      BrowserConditionType = "IE"
	BrowserConditionTypeFirefox BrowserConditionType = "FIREFOX"
	BrowserConditionTypeSafari  BrowserConditionType = "SAFARI"
	BrowserConditionTypeOpera   BrowserConditionType = "OPERA"
	BrowserConditionTypeOther   BrowserConditionType = "OTHER"
)
