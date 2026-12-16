package types

type Segment interface {
	Id() int
	AudienceTracking() bool
}
