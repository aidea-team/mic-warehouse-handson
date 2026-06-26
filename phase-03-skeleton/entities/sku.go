package entities

import (
	"fmt"
	"regexp"
)

// skuPattern: uppercase letters, digits and hyphens, length 3..32.
var skuPattern = regexp.MustCompile(`^[A-Z0-9-]{3,32}$`)

// SKU is a value object: the article code. No identity; equality by value.
// The zero value is invalid — always build through NewSKU.
type SKU struct {
	value string
}

// NewSKU is the only way to obtain a SKU. It fails loud on bad input.
func NewSKU(s string) (SKU, error) {
	if !skuPattern.MatchString(s) {
		return SKU{}, fmt.Errorf("invalid SKU %q: must match %s", s, skuPattern.String())
	}
	return SKU{value: s}, nil
}

// String returns the raw code.
func (s SKU) String() string { return s.value }

// Equals compares two SKUs by value.
func (s SKU) Equals(other SKU) bool { return s.value == other.value }

// IsZero reports whether this is the (invalid) zero value.
func (s SKU) IsZero() bool { return s.value == "" }
