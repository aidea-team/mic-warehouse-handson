package entities

import "testing"

func TestNewSKU_Valid(t *testing.T) {
	for _, in := range []string{"ABC", "SW-0025", "A1B2", "X-Y-Z", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" /* 32 */} {
		if _, err := NewSKU(in); err != nil {
			t.Errorf("NewSKU(%q) unexpected error: %v", in, err)
		}
	}
}

func TestNewSKU_Rejects(t *testing.T) {
	for _, in := range []string{
		"",                                  // empty
		"ab",                                // too short
		"AB",                                // too short (2)
		"sw-0025",                           // lowercase
		"SW_0025",                           // underscore not allowed
		"SW 0025",                           // space
		"SKÜ-1",                             // non-ASCII
		"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", // 33, too long
	} {
		if _, err := NewSKU(in); err == nil {
			t.Errorf("NewSKU(%q) expected error, got nil", in)
		}
	}
}

func TestSKU_EqualsByValue(t *testing.T) {
	a, _ := NewSKU("SW-0025")
	b, _ := NewSKU("SW-0025")
	c, _ := NewSKU("HW-0001")
	if !a.Equals(b) {
		t.Error("equal SKUs should compare equal")
	}
	if a.Equals(c) {
		t.Error("different SKUs should not compare equal")
	}
}

func TestSKU_ZeroValueIsInvalid(t *testing.T) {
	var s SKU
	if !s.IsZero() {
		t.Error("zero SKU should report IsZero")
	}
}
