package plaid

import (
	"strings"
)

// SupportedCanonicalSubtype returns true for checking, savings, and credit card accounts.
func SupportedCanonicalSubtype(accountType, subtype string) bool {
	accountType = strings.ToLower(strings.TrimSpace(accountType))
	subtype = strings.ToLower(strings.TrimSpace(subtype))

	switch accountType {
	case "depository":
		return subtype == "checking" || subtype == "savings"
	case "credit":
		return subtype == "credit card"
	default:
		return false
	}
}