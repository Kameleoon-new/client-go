package types

import "github.com/Kameleoon/client-go/v3/logging"

type ConsentBlockingBehaviour = int8

const (
	PartiallyBlockedByConsent  ConsentBlockingBehaviour = 0
	CompletelyBlockedByConsent ConsentBlockingBehaviour = 1
)

const (
	PartiallyBlockedByConsentStr  = "PARTIALLY_BLOCK"
	CompletelyBlockedByConsentStr = "FULLY_BLOCK"
	// Also sent by the service: it is handled as a partial block
	doNotBlockByConsentStr = "DO_NOT_BLOCK"
)

func ConsentBlockingBehaviourFromStr(str string) ConsentBlockingBehaviour {
	switch str {
	case PartiallyBlockedByConsentStr, doNotBlockByConsentStr:
		return PartiallyBlockedByConsent
	case CompletelyBlockedByConsentStr:
		return CompletelyBlockedByConsent
	}
	// A missing or unknown behavior must not let through what the visitor may have opted out of
	logging.Warning("Unexpected consentOptOutBehavior '%s': %s is used", str, CompletelyBlockedByConsentStr)
	return CompletelyBlockedByConsent
}
