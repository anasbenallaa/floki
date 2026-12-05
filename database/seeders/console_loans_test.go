package seeders

import (
	"encoding/json"
	"testing"
	"time"

	"go.laravel.com/date"
)

func TestLastOfMonthIsTheDueDateOfAMonth(t *testing.T) {
	tests := map[string][2]int{
		"2026-12-31": {2026, 12},
		"2027-01-31": {2027, 1},
		"2026-02-28": {2026, 2},
		"2028-02-29": {2028, 2},
		"2026-11-30": {2026, 11},
	}

	for want, in := range tests {
		got, err := lastOfMonth(in[0], in[1])
		if err != nil {
			t.Fatalf("%d-%d: %v", in[0], in[1], err)
		}
		if got.String() != want {
			t.Errorf("%d-%d is %s, want %s", in[0], in[1], got, want)
		}
	}

	if _, err := lastOfMonth(2026, 0); err == nil {
		t.Error("month 0 was accepted")
	}
}

func TestAConsoleLoanReadsTheNameAndDateOfEachSide(t *testing.T) {
	var data consoleLoans
	if err := json.Unmarshal([]byte(`{
		"lent": [{
			"borrower_name": "Omar",
			"amount": 1000,
			"issued_date": "2026-03-10",
			"due_month": 12,
			"due_year": 2026,
			"notes": "For a car",
			"repayments": [{"amount": 300, "date": "2026-05-02", "notes": "Cash"}]
		}],
		"borrowed": [{
			"lender_name": "Bank",
			"amount": 5000.5,
			"borrowed_date": "2026-01-15",
			"due_month": 1,
			"due_year": 2027,
			"repayments": []
		}]
	}`), &data); err != nil {
		t.Fatal(err)
	}

	if data.Lent[0].BorrowerName != "Omar" || data.Lent[0].IssuedDate != (date.Date{Year: 2026, Month: time.March, Day: 10}) {
		t.Errorf("lent is %+v", data.Lent[0])
	}
	if data.Lent[0].Amount != 100000 || data.Borrowed[0].Amount != 500050 {
		t.Errorf("amounts are %d and %d", data.Lent[0].Amount, data.Borrowed[0].Amount)
	}
	if data.Borrowed[0].LenderName != "Bank" || data.Borrowed[0].BorrowedDate != (date.Date{Year: 2026, Month: time.January, Day: 15}) {
		t.Errorf("borrowed is %+v", data.Borrowed[0])
	}
	if *data.Lent[0].Notes != "For a car" || *data.Lent[0].Repayments[0].Notes != "Cash" {
		t.Errorf("notes are %+v", data.Lent[0])
	}
}
