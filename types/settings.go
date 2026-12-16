package types

type Settings interface {
	StreamingMode() bool
	IsConsentRequired() bool
	BlockingBehaviourIfConsentNotGiven() ConsentBlockingBehaviour
	DataApiHost() string
	StreamingApiHost() string
	AccessTokenHost() string
}
