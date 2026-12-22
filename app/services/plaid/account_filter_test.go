package plaid

import "testing"

func TestSupportedCanonicalSubtype(t *testing.T) {
	cases := []struct {
		typ, subtype string
		want         bool
	}{
		{"depository", "checking", true},
		{"depository", "savings", true},
		{"credit", "credit card", true},
		{"depository", "money market", false},
		{"investment", "brokerage", false},
	}
	for _, tc := range cases {
		if got := SupportedCanonicalSubtype(tc.typ, tc.subtype); got != tc.want {
			t.Fatalf("%s/%s => %v, want %v", tc.typ, tc.subtype, got, tc.want)
		}
	}
}