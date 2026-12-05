package seeders

import (
	"bytes"
	"fmt"
	"math/big"
	"strings"
)

// Cents is an amount from a file, which has its major units with at most two decimals, like 12.5 or 8756.47. It's read
// from the text of the number, as a float would drift.
type Cents int64

func (c *Cents) UnmarshalJSON(data []byte) error {
	data = bytes.Trim(data, `"`)
	if string(data) == "null" {
		return nil
	}

	cents, err := parseCents(string(data))
	if err != nil {
		return err
	}

	*c = Cents(cents)

	return nil
}

func parseCents(text string) (int64, error) {
	whole, fraction, _ := strings.Cut(strings.TrimSpace(text), ".")

	sign := int64(1)
	if strings.HasPrefix(whole, "-") {
		sign, whole = -1, whole[1:]
	}

	if whole == "" || strings.Trim(whole+fraction, "0123456789") != "" {
		return 0, fmt.Errorf("%q isn't an amount", text)
	}

	if len(fraction) > 2 {
		if strings.Trim(fraction[2:], "0") != "" {
			return 0, fmt.Errorf("%q has more than two decimals", text)
		}

		fraction = fraction[:2]
	}

	digits, ok := new(big.Int).SetString(whole+fraction+strings.Repeat("0", 2-len(fraction)), 10)
	if !ok || !digits.IsInt64() {
		return 0, fmt.Errorf("%q is too large", text)
	}

	return sign * digits.Int64(), nil
}
