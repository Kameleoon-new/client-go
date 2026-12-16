package configuration

import (
	"encoding/json"
	"fmt"

	"github.com/Kameleoon/client-go/v3/logging"
	"github.com/Kameleoon/client-go/v3/types"
)

const (
	consentPolicyRequired    = "REQUIRED"
	consentPolicyNotRequired = "NOT_REQUIRED"

	configUpdateModePolling   = "POLLING"
	configUpdateModeStreaming = "STREAMING"
	// Streaming for server-side SDKs only, this one included
	configUpdateModeStreamingServerOnly = "STREAMING_SERVER_ONLY"
)

type Settings struct {
	streamingMode                      bool
	isConsentRequired                  bool
	blockingBehaviourIfConsentNotGiven types.ConsentBlockingBehaviour
	dataApiHost                        string
	streamingApiHost                   string
	accessTokenHost                    string
}

func (s Settings) String() string {
	return fmt.Sprintf(
		"Settings{streamingMode:%v,isConsentRequired:%v,dataApiHost:'%v',streamingApiHost:'%v',accessTokenHost:'%v'}",
		s.streamingMode, s.isConsentRequired, s.dataApiHost, s.streamingApiHost, s.accessTokenHost)
}

func (s *Settings) UnmarshalJSON(data []byte) error {
	// Any JSON value is read for the first three fields: a value of a wrong type does not fail the data file
	var sm = struct {
		ConfigUpdateMode      interface{} `json:"configUpdateMode"`
		ConsentPolicy         interface{} `json:"consentPolicy"`
		ConsentOptOutBehavior interface{} `json:"consentOptOutBehavior"`
		DataApiHost           string      `json:"dataApiHost"`
		StreamingApiHost      string      `json:"streamingApiHost"`
		AccessTokenHost       string      `json:"accessTokenHost"`
	}{}
	if err := json.Unmarshal(data, &sm); err != nil {
		return err
	}
	s.streamingMode = isStreamingConfigUpdateMode(stringOrEmpty(sm.ConfigUpdateMode))
	s.isConsentRequired = isConsentRequired(stringOrEmpty(sm.ConsentPolicy))
	s.blockingBehaviourIfConsentNotGiven = types.ConsentBlockingBehaviourFromStr(stringOrEmpty(sm.ConsentOptOutBehavior))
	s.dataApiHost = sm.DataApiHost
	s.streamingApiHost = sm.StreamingApiHost
	s.accessTokenHost = sm.AccessTokenHost
	return nil
}

// A missing field, null and a value which is not a string are read as an empty value
func stringOrEmpty(value interface{}) string {
	str, _ := value.(string)
	return str
}

// The values are compared as they are, without changing the letter case.
// An empty or unknown value is replaced by the default one with a warning

func isConsentRequired(consentPolicy string) bool {
	switch consentPolicy {
	case consentPolicyRequired:
		return true
	case consentPolicyNotRequired:
		return false
	default:
		// A missing or unknown policy must not turn tracking on without consent
		logging.Warning("Unexpected consentPolicy '%s': %s is used", consentPolicy, consentPolicyRequired)
		return true
	}
}

func isStreamingConfigUpdateMode(configUpdateMode string) bool {
	switch configUpdateMode {
	case configUpdateModeStreaming, configUpdateModeStreamingServerOnly:
		return true
	case configUpdateModePolling:
		return false
	default:
		logging.Warning("Unexpected configUpdateMode '%s': %s is used", configUpdateMode, configUpdateModePolling)
		return false
	}
}

// StreamingMode is true when configuration updates are to be received as streaming events
// rather than polled.
func (s Settings) StreamingMode() bool {
	return s.streamingMode
}

func (s Settings) IsConsentRequired() bool {
	return s.isConsentRequired
}

func (s Settings) BlockingBehaviourIfConsentNotGiven() types.ConsentBlockingBehaviour {
	return s.blockingBehaviourIfConsentNotGiven
}

func (s Settings) DataApiHost() string {
	return s.dataApiHost
}

func (s Settings) StreamingApiHost() string {
	return s.streamingApiHost
}

func (s Settings) AccessTokenHost() string {
	return s.accessTokenHost
}
