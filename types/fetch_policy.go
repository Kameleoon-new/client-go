package types

import (
	"fmt"
	"time"
)

// FetchPolicyKind is the kind of a `FetchPolicy`.
type FetchPolicyKind uint8

const (
	// FetchPolicyKindAlways fetches on every call.
	FetchPolicyKindAlways FetchPolicyKind = 0
	// FetchPolicyKindPerSession fetches once per visitor session.
	FetchPolicyKindPerSession FetchPolicyKind = 1
	// FetchPolicyKindMaxAge fetches only if the previous fetch is older than the max age.
	FetchPolicyKindMaxAge FetchPolicyKind = 2
)

func (k FetchPolicyKind) String() string {
	switch k {
	case FetchPolicyKindAlways:
		return "ALWAYS"
	case FetchPolicyKindPerSession:
		return "PER_SESSION"
	case FetchPolicyKindMaxAge:
		return "MAX_AGE"
	}
	return ""
}

// FetchPolicy defines when remote visitor data is fetched from the Data API.
// The zero value is the default policy, `NewFetchPolicyAlways()`.
//
// The filter of a call is not taken into account: a call is skipped even if the previous fetch of the visitor
// used another filter.
type FetchPolicy struct {
	kind   FetchPolicyKind
	maxAge time.Duration
}

// NewFetchPolicyAlways creates a `FetchPolicy` that fetches on every call. This is the default.
func NewFetchPolicyAlways() FetchPolicy {
	return FetchPolicy{kind: FetchPolicyKindAlways}
}

// NewFetchPolicyPerSession creates a `FetchPolicy` that fetches once per visitor session.
func NewFetchPolicyPerSession() FetchPolicy {
	return FetchPolicy{kind: FetchPolicyKindPerSession}
}

// NewFetchPolicyMaxAge creates a `FetchPolicy` that fetches only if the previous fetch is older than `maxAge`.
func NewFetchPolicyMaxAge(maxAge time.Duration) FetchPolicy {
	return FetchPolicy{kind: FetchPolicyKindMaxAge, maxAge: maxAge}
}

// Kind returns the kind of the policy.
func (p FetchPolicy) Kind() FetchPolicyKind {
	return p.kind
}

// MaxAge returns the maximum age of the fetched data; zero unless `Kind()` is `FetchPolicyKindMaxAge`.
func (p FetchPolicy) MaxAge() time.Duration {
	return p.maxAge
}

func (p FetchPolicy) String() string {
	return fmt.Sprintf("FetchPolicy{kind:%s,maxAge:%s}", p.kind, p.maxAge)
}
