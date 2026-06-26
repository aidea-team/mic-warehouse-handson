package entities

import (
	"fmt"
	"regexp"
)

// currencyPattern: ISO-4217 alphabetic code, three uppercase letters.
var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

// Money is a value object: an integer amount in cents plus an ISO-4217 currency.
// No identity; equality by value. Money(0, "EUR") is a valid Money — the
// stricter "price > 0" rule lives on the Article aggregate, not here.
type Money struct {
	cents    int64
	currency string
}

// NewMoney is the only way to obtain a Money. It rejects negative amounts and
// malformed currencies.
func NewMoney(cents int64, currency string) (Money, error) {
	if cents < 0 {
		return Money{}, fmt.Errorf("invalid money: cents must be >= 0, got %d", cents)
	}
	if !currencyPattern.MatchString(currency) {
		return Money{}, fmt.Errorf("invalid currency %q: must be three uppercase letters (ISO-4217)", currency)
	}
	return Money{cents: cents, currency: currency}, nil
}

// Cents returns the amount in minor units.
func (m Money) Cents() int64 { return m.cents }

// Currency returns the ISO-4217 code.
func (m Money) Currency() string { return m.currency }

// Equals compares amount and currency.
func (m Money) Equals(other Money) bool {
	return m.cents == other.cents && m.currency == other.currency
}

// IsPositive reports whether the amount is strictly greater than zero.
func (m Money) IsPositive() bool { return m.cents > 0 }

// String renders the amount for logs/debug, e.g. "1569.12 EUR".
func (m Money) String() string {
	return fmt.Sprintf("%d.%02d %s", m.cents/100, m.cents%100, m.currency)
}
