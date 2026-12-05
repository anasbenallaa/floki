package seeders

import (
	"encoding/json"
	"testing"
)

func TestCentsAreExactFromTheTextOfTheNumber(t *testing.T) {
	tests := map[string]int64{
		"160":     16000,
		"12.5":    1250,
		"8756.47": 875647,
		"1300.1":  130010,
		"0.07":    7,
		"-3.20":   -320,
		"1.230":   123,
		"97565.6": 9756560,
		"1.10":    110,
	}

	for text, want := range tests {
		var got Cents
		if err := json.Unmarshal([]byte(text), &got); err != nil {
			t.Fatalf("%s: %v", text, err)
		}

		if int64(got) != want {
			t.Errorf("%s is %d cents, want %d", text, got, want)
		}
	}
}

func TestCentsRefuseWhatIsNotAnAmountOrNeedsMoreDecimals(t *testing.T) {
	for _, text := range []string{"1.234", "1e3", `"abc"`, "-", ".5", "92233720368547758.08"} {
		var got Cents
		if err := json.Unmarshal([]byte(text), &got); err == nil {
			t.Errorf("%s was read as %d cents", text, got)
		}
	}
}
