package ginkgo

import (
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
)

type HaveCoherentStateMatcher struct{}

func (h HaveCoherentStateMatcher) Match(actual interface{}) (success bool, err error) {
	_ = "STUB: not implemented"
	return false, nil
}

// it's random, a ledger could not have been targeted
// just in case, check if the ledger has transactions

func (h HaveCoherentStateMatcher) FailureMessage(_ interface{}) (message string) {
	_ = "STUB: not implemented"
	return ""
}

func (h HaveCoherentStateMatcher) NegatedFailureMessage(_ interface{}) (message string) {
	_ = "STUB: not implemented"
	return ""
}

var _ types.GomegaMatcher = (*HaveCoherentStateMatcher)(nil)

func HaveCoherentState() *HaveCoherentStateMatcher { _ = "STUB: not implemented"; return nil }

type PayloadMatcher interface {
	Match(actual interface{}) error
}

type NoOpPayloadMatcher struct{}

func (n NoOpPayloadMatcher) Match(interface{}) error { _ = "STUB: not implemented"; return nil }

var _ PayloadMatcher = (*NoOpPayloadMatcher)(nil)

type StructPayloadMatcher struct {
	expected any
}

func (e StructPayloadMatcher) Match(payload interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// unmarshalledPayload is actually a pointer
// as it is seen as "any" by the code, we use reflection to get the targeted valud

func WithPayload(v any) StructPayloadMatcher {
	_ = "STUB: not implemented"
	return *new(StructPayloadMatcher)
}

var _ PayloadMatcher = (*StructPayloadMatcher)(nil)

// todo(libs): move in shared libs
type EventMatcher struct {
	eventName string
	matchers  []PayloadMatcher
	err       error
}

func (e *EventMatcher) Match(actual any) (success bool, err error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (e *EventMatcher) FailureMessage(_ any) (message string) { _ = "STUB: not implemented"; return "" }

func (e *EventMatcher) NegatedFailureMessage(_ any) (message string) {
	_ = "STUB: not implemented"
	return ""
}

var _ types.GomegaMatcher = (*EventMatcher)(nil)

func Event(eventName string, matchers ...PayloadMatcher) types.GomegaMatcher {
	_ = "STUB: not implemented"
	return *new(types.GomegaMatcher)
}
