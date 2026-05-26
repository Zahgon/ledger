package ledger

import (
	"regexp"

	"github.com/formancehq/go-libs/v5/pkg/types/metadata"
)

type ChartAccountRules struct{}

type ChartAccountMetadata struct {
	Default *string `json:"default,omitempty"`
}

type ChartAccount struct {
	Metadata map[string]ChartAccountMetadata
	Rules    ChartAccountRules
}

type ChartSegment struct {
	VariableSegment *ChartVariableSegment
	FixedSegments   map[string]ChartSegment
	Account         *ChartAccount
}

type ChartVariableSegment struct {
	ChartSegment

	Pattern *string
	Label   string
}

const PROPERTY_PREFIX = "."
const PATTERN_KEY = PROPERTY_PREFIX + "pattern"
const SELF_KEY = PROPERTY_PREFIX + "self"
const RULES_KEY = PROPERTY_PREFIX + "rules"
const METADATA_KEY = PROPERTY_PREFIX + "metadata"

type ChartOfAccounts map[string]ChartSegment

var ChartSegmentRegexp = regexp.MustCompile(`^(\$|\.)?[a-zA-Z0-9_-]+$`)

func ValidateSegment(addr string) bool { _ = "STUB: not implemented"; return false }

func (s *ChartOfAccounts) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

// prevent .pattern on root segments

func (s *ChartSegment) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

func (s ChartOfAccounts) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (s ChartSegment) marshalJsonObject() (map[string]any, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Never emitted for now

func (s ChartSegment) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (s ChartVariableSegment) MarshalJSON() ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func findAccountSchema(path []string, fixedSegments map[string]ChartSegment, variableSegment *ChartVariableSegment, account []string) (*ChartAccount, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *ChartOfAccounts) FindAccountSchema(account string) (*ChartAccount, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *ChartOfAccounts) ValidatePosting(posting Posting) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *ChartAccount) DefaultMetadata() metadata.Metadata {
	_ = "STUB: not implemented"
	return *new(metadata.Metadata)
}
