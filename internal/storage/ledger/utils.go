package ledger

import (
	"github.com/uptrace/bun"

	"github.com/formancehq/go-libs/v5/pkg/query"
)

func isPartialAddress(address string) bool { _ = "STUB: not implemented"; return false }

func filterAccountAddress(address, key string) string { _ = "STUB: not implemented"; return "" }

// collectAddressFilters visits all address filter values (without short-circuiting)
// and returns the collected addresses and whether any partial address was found.
func collectAddressFilters(q interface {
	UseFilter(string, ...func(any) bool) bool
}) ([]string, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

// $in operator passes arrays — these are always exact addresses,
// not partial, so we skip them (no GIN index optimization possible).

// applyLateralAddressFilter conditionally pushes the address filter into a
// LATERAL join subquery when canPush is true and there are addresses to filter.
func applyLateralAddressFilter(subQuery *bun.SelectQuery, addresses []string, canPush bool) *bun.SelectQuery {
	_ = "STUB: not implemented"
	return nil
}

// canPushAddressFilterToLateral checks whether it is safe to push the address
// filter into the LATERAL join by inspecting the query builder's JSON AST.
//
// The optimization is UNSAFE when:
//   - An address filter is inside a $not (at any depth): the lateral keeps
//     matching rows, but the outer WHERE negates them → 0 results.
//   - An address filter is inside a $or that also has branches without address
//     filters: the lateral excludes rows matching the non-address branch → missing results.
//
// The optimization is SAFE when:
//   - $not only wraps non-address filters (e.g. metadata)
//   - $or wraps a single item (no-op wrapper)
//   - $or branches all contain address filters
//   - Pure $and at any depth
func canPushAddressFilterToLateral(builder query.Builder) bool {
	_ = "STUB: not implemented"
	return false
}

// isAddressKey returns true if the key refers to an address/account field.
func isAddressKey(key string) bool { _ = "STUB: not implemented"; return false }

// isLeafOperator returns true for query leaf operators ($match, $gt, etc).
// Must match leaf operators in go-libs/v3/query/expression.go (mapMapToExpression).
func isLeafOperator(op string) bool { _ = "STUB: not implemented"; return false }

// nodeContainsAddressFilter checks whether a JSON AST subtree contains
// any filter on an address/account field.
func nodeContainsAddressFilter(node map[string]any) bool { _ = "STUB: not implemented"; return false }

// isNodeSafeForLateral walks the JSON AST and checks whether pushing the
// address filter into the LATERAL join would produce correct results.
// insideNot tracks whether we are inside a $not ancestor.
func isNodeSafeForLateral(node map[string]any, insideNot bool) bool {
	_ = "STUB: not implemented"
	return false
}

// Address filter inside $not → unsafe

// NOT(A OR B) = NOT A AND NOT B — if any branch contains
// an address filter, that becomes a negated address → unsafe.
// nodeContainsAddressFilter already checks the full subtree,
// so no further recursion is needed.

// $or with multiple branches: unsafe if it mixes branches
// that contain address filters with branches that don't.

// Recurse into children for nested issues

// buildAddressFilterForLateral builds an OR condition of all address filters
// to push into a LATERAL join, allowing Postgres to use the GIN index on address_array.
func buildAddressFilterForLateral(addresses []string) string { _ = "STUB: not implemented"; return "" }

func explodeAddress(address string) map[string]any { _ = "STUB: not implemented"; return nil }
