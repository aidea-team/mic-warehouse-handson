package entities

import "testing"

func TestNewMoney_Valid(t *testing.T) {
	m, err := NewMoney(156912, "EUR")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.Cents() != 156912 || m.Currency() != "EUR" {
		t.Errorf("got %d %s", m.Cents(), m.Currency())
	}
}

func TestNewMoney_ZeroIsValid(t *testing.T) {
	// Money(0,"EUR") is a valid Money — the price>0 rule lives on Article, not here.
	if _, err := NewMoney(0, "EUR"); err != nil {
		t.Errorf("zero Money should be valid: %v", err)
	}
}

func TestNewMoney_Rejects(t *testing.T) {
	cases := []struct {
		cents    int64
		currency string
	}{
		{-1, "EUR"},   // negative
		{100, "eur"},  // lowercase
		{100, "EU"},   // too short
		{100, "EURO"}, // too long
		{100, "E1R"},  // digit
		{100, ""},     // empty
	}
	for _, c := range cases {
		if _, err := NewMoney(c.cents, c.currency); err == nil {
			t.Errorf("NewMoney(%d,%q) expected error, got nil", c.cents, c.currency)
		}
	}
}

func TestMoney_EqualsByValue(t *testing.T) {
	a, _ := NewMoney(100, "EUR")
	b, _ := NewMoney(100, "EUR")
	cDiffAmount, _ := NewMoney(200, "EUR")
	dDiffCurrency, _ := NewMoney(100, "USD")
	if !a.Equals(b) {
		t.Error("equal Money should compare equal")
	}
	if a.Equals(cDiffAmount) || a.Equals(dDiffCurrency) {
		t.Error("different Money should not compare equal")
	}
}

func TestMoney_IsPositive(t *testing.T) {
	zero, _ := NewMoney(0, "EUR")
	pos, _ := NewMoney(1, "EUR")
	if zero.IsPositive() {
		t.Error("zero should not be positive")
	}
	if !pos.IsPositive() {
		t.Error("1 cent should be positive")
	}
}
