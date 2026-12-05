package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func electricityInput(values map[string]any) map[string]any {
	reading := map[string]any{
		"year":             2026,
		"month":            9,
		"current_index":    84_700,
		"household":        84_700,
		"read_on":          "2026-09-30",
		"previous_read_on": "2026-08-31",
		"extras":           []any{},
		"notes":            "",
	}
	for key, value := range values {
		reading[key] = value
	}

	return reading
}

func latestElectricity(t *testing.T, client *laraveltest.Client) models.ElectricityStatement {
	t.Helper()

	statement, err := model.Query[models.ElectricityStatement]().OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return statement
}

func TestElectricityNeedsAVerifiedUser(t *testing.T) {
	client := tests.New(t)

	client.Get("/electricity").AssertRedirect("/login")
	client.Get("/settings/electricity").AssertRedirect("/login")

	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })
	client.ActingAs(&user).Get("/electricity").AssertRedirect("/email/verify")
	client.ActingAs(&user).Get("/settings/electricity").AssertRedirect("/email/verify")
}

func TestElectricitySettingsStartWithTheConsoleTariff(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/electricity").
		AssertInertia("settings/Electricity").
		AssertProp("setting.account_name", "Sayda").
		AssertProp("setting.starting_index", 0).
		AssertProp("setting.tariff.day_basis", 30).
		AssertProp("setting.tariff.vat_rate", 2000).
		AssertProp("setting.tariff.tppan_share", 5000).
		AssertProp("setting.tariff.fee_share", 5000).
		AssertProp("setting.tariff.tranches.3.rate", 973000).
		AssertProp("setting.tariff.tranches.3.selective", true).
		AssertProp("setting.tariff.tranches.5.up_to", nil).
		AssertProp("defaults.fixed_fees.0.amount", 715)

	client.AssertDatabaseCount("electricity_settings", 0)
}

func TestElectricitySettingsAreSavedAndChecked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	settings := func(change func(models.ElectricityTariff) models.ElectricityTariff) map[string]any {
		return map[string]any{
			"account_name":   "Sayda",
			"meter_number":   "SM-1",
			"starting_index": 1_500,
			"tariff":         change(models.DefaultElectricityTariff()),
		}
	}

	browser.PatchJSON("/settings/electricity", settings(func(t models.ElectricityTariff) models.ElectricityTariff {
		t.Tranches[1].UpTo = new(int64(90_000))
		return t
	})).AssertInvalid("tariff.tranches.1.up_to")
	browser.PatchJSON("/settings/electricity", settings(func(t models.ElectricityTariff) models.ElectricityTariff {
		t.Tranches[5].UpTo = new(int64(900_000))
		return t
	})).AssertInvalid("tariff.tranches.5.up_to")
	browser.PatchJSON("/settings/electricity", settings(func(t models.ElectricityTariff) models.ElectricityTariff {
		t.Tranches[4].Selective = false
		return t
	})).AssertInvalid("tariff.tranches.4.selective")
	browser.PatchJSON("/settings/electricity", settings(func(t models.ElectricityTariff) models.ElectricityTariff {
		t.TPPANBands[0].Width = nil
		return t
	})).AssertInvalid("tariff.tppan_bands.0.width")
	browser.PatchJSON("/settings/electricity", settings(func(t models.ElectricityTariff) models.ElectricityTariff {
		t.VATRate = 10001
		t.Tranches[0].Label = ""
		return t
	})).AssertInvalid("tariff.vat_rate", "tariff.tranches.0.label")
	client.AssertDatabaseCount("electricity_settings", 0)

	browser.PatchJSON("/settings/electricity", settings(func(t models.ElectricityTariff) models.ElectricityTariff {
		t.TPPANShare = 10000
		return t
	})).AssertRedirect("/settings/electricity")

	browser.Get("/settings/electricity").
		AssertProp("setting.meter_number", "SM-1").
		AssertProp("setting.starting_index", 1500).
		AssertProp("setting.tariff.tppan_share", 10000)
	client.AssertDatabaseCount("electricity_settings", 1)
}

func TestElectricityReceiptsFollowTheConsole(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.Get("/electricity").AssertInertia("electricity/Index").AssertProp("statements", []any{})

	browser.PostJSON("/electricity/preview", electricityInput(nil)).
		AssertOK().
		AssertJSONPath("total", 8708).
		AssertJSONPath("tranche", 1).
		AssertJSONPath("tppan.exempt", true)
	client.AssertDatabaseCount("electricity_statements", 0)

	browser.PostJSON("/electricity", electricityInput(nil))
	september := latestElectricity(t, client)
	browser.Get(fmt.Sprintf("/electricity/%d", september.ID)).
		AssertInertia("electricity/Edit").
		AssertProp("statement.status", "draft").
		AssertProp("statement.account_name", "Sayda").
		AssertProp("statement.previous_index", 0).
		AssertProp("statement.total", 8708).
		AssertProp("statement.calculation.days", 30)

	// October can't start before September is confirmed...
	october := electricityInput(map[string]any{"month": 10, "current_index": 100_200, "household": 322_000, "read_on": "2026-10-31"})
	browser.PostJSON("/electricity", october).AssertInvalid("month")
	browser.Post(fmt.Sprintf("/electricity/%d/confirmation", september.ID), nil)

	browser.PostJSON("/electricity/preview", october).AssertJSONPath("tranche", 5).AssertJSONPath("tppan.amount", 2445)
	browser.PostJSON("/electricity", october)
	second := latestElectricity(t, client)
	if second.PreviousIndex != 84_700 || second.PreviousReadOn.String() != "2026-09-30" || second.Total != 5664 {
		t.Errorf("October starts at %d on %s and comes to %d", second.PreviousIndex, second.PreviousReadOn, second.Total)
	}

	browser.Get("/electricity").
		AssertProp("statements.0.month", 10).
		AssertProp("statements.1.month", 9).
		AssertProp("statements.1.status", "confirmed")
}

func TestElectricityKeepsTheTariffItWasSavedWith(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.PostJSON("/electricity", electricityInput(map[string]any{"confirm": true}))
	statement := latestElectricity(t, client)

	tariff := models.DefaultElectricityTariff()
	tariff.Tranches[0].Rate = 2_000_000
	browser.PatchJSON("/settings/electricity", map[string]any{"account_name": "Sayda", "starting_index": 0, "tariff": tariff}).
		AssertRedirect("/settings/electricity")

	page := fmt.Sprintf("/electricity/%d", statement.ID)
	browser.Get(page).AssertProp("statement.status", "confirmed").AssertProp("statement.total", 8708)
	browser.PatchJSON(page, electricityInput(nil)).AssertInvalid("status")

	browser.Delete(page + "/confirmation")
	browser.PatchJSON(page, electricityInput(map[string]any{"notes": "New rates"})).AssertRedirect(page)
	browser.Get(page).
		AssertProp("statement.status", "draft").
		AssertProp("statement.notes", "New rates").
		AssertProp("statement.calculation.tariff.tranches.0.rate", 2_000_000).
		AssertProp("statement.total", 21405)
}

func TestElectricityReadingsAreCheckedByTheServer(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	for field, values := range map[string]map[string]any{
		"household":        {"household": 84_699},
		"read_on":          {"read_on": "2026-08-31"},
		"previous_read_on": {"previous_read_on": nil},
		"month":            {"month": 13},
		"extras.0.label":   {"extras": []any{map[string]any{"label": "", "amount": 100}}},
	} {
		browser.PostJSON("/electricity", electricityInput(values)).AssertInvalid(field)
	}

	browser.PatchJSON("/settings/electricity", map[string]any{
		"account_name": "Sayda", "starting_index": 90_000, "tariff": models.DefaultElectricityTariff(),
	})
	browser.PostJSON("/electricity", electricityInput(nil)).AssertInvalid("current_index")

	client.AssertDatabaseCount("electricity_statements", 0)
}

func TestElectricityMonthsStayInOrder(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.PostJSON("/electricity", electricityInput(map[string]any{"confirm": true}))
	september := latestElectricity(t, client)
	browser.PostJSON("/electricity", electricityInput(map[string]any{"month": 10, "current_index": 90_000, "household": 90_000, "read_on": "2026-10-31"}))
	october := latestElectricity(t, client)

	browser.PostJSON("/electricity", electricityInput(map[string]any{"month": 8, "read_on": "2026-08-30", "previous_read_on": "2026-07-31"})).
		AssertInvalid("month")
	browser.PostJSON("/electricity", electricityInput(map[string]any{"month": 10})).AssertInvalid("month")

	page := fmt.Sprintf("/electricity/%d", september.ID)
	browser.Delete(page + "/confirmation")
	browser.PatchJSON(page, electricityInput(map[string]any{"current_index": 85_000})).AssertInvalid("current_index")
	browser.PatchJSON(page, electricityInput(map[string]any{"month": 7})).AssertInvalid("month")
	browser.PatchJSON(page, electricityInput(map[string]any{"household": 322_000})).AssertRedirect(page)

	browser.Delete(page).AssertInvalid("status")
	browser.Delete(fmt.Sprintf("/electricity/%d", october.ID)).AssertRedirect("/electricity")
	browser.Delete(page).AssertRedirect("/electricity")
	client.AssertDatabaseCount("electricity_statements", 0)
}

func TestElectricityReceiptsArePaid(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)
	client.TravelTo(time.Date(2026, 10, 5, 12, 0, 0, 0, time.UTC))

	browser.PostJSON("/electricity", electricityInput(nil))
	page := fmt.Sprintf("/electricity/%d", latestElectricity(t, client).ID)

	browser.PutJSON(page+"/payment", map[string]any{"paid_on": "2026-12-01"}).AssertInvalid("paid_on")
	browser.PutJSON(page+"/payment", map[string]any{"paid_on": "2026-10-04"})
	browser.Get(page).AssertProp("statement.paid_on", "2026-10-04").AssertProp("statement.status", "draft")

	browser.Delete(page + "/payment")
	browser.Get(page).AssertProp("statement.paid_on", nil)
}

func TestElectricityOfOthersCantBeOpened(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	client.ActingAs(&owner).PostJSON("/electricity", electricityInput(nil))
	statement := latestElectricity(t, client)

	user := client.Create(factories.User)
	browser := client.ActingAs(&user)
	page := fmt.Sprintf("/electricity/%d", statement.ID)

	browser.Get(page).AssertNotFound()
	browser.PatchJSON(page, electricityInput(nil)).AssertNotFound()
	browser.Delete(page).AssertNotFound()
	browser.Post(page+"/confirmation", nil).AssertNotFound()
	browser.Delete(page + "/confirmation").AssertNotFound()
	browser.PutJSON(page+"/payment", map[string]any{"paid_on": "2026-10-04"}).AssertNotFound()
	browser.Delete(page + "/payment").AssertNotFound()
	browser.PostJSON("/electricity/preview", electricityInput(map[string]any{"statement_id": statement.ID})).AssertNotFound()

	// Their months are their own, so the same month is free...
	browser.Get("/electricity").AssertProp("statements", []any{})
	browser.PostJSON("/electricity", electricityInput(nil)).AssertRedirect(fmt.Sprintf("/electricity/%d", statement.ID+1))
	client.AssertDatabaseCount("electricity_statements", 2)
}

func TestConfirmedElectricityKeepsTheFeesItWasSavedWith(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.PostJSON("/electricity", electricityInput(map[string]any{"confirm": true}))
	statement := latestElectricity(t, client)

	// A receipt that was confirmed when the fees were still charged in full stays as it was...
	calculation := statement.Calculation.V
	calculation.Total = 9782
	statement.Total = 9782
	statement.Calculation = db.NewJSON(calculation)
	if err := model.Save(client.Context(), &statement); err != nil {
		t.Fatal(err)
	}

	page := fmt.Sprintf("/electricity/%d", statement.ID)
	browser.Get(page).AssertProp("statement.total", 9782)

	browser.Delete(page + "/confirmation")
	browser.Get(page).AssertProp("statement.status", "draft").AssertProp("statement.total", 9782)

	browser.PatchJSON(page, electricityInput(nil)).AssertRedirect(page)
	browser.Get(page).AssertProp("statement.total", 8708)
}

func TestElectricityReceiptsAreNamedByTheTimeTheyWereMade(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)
	// The name is the time on the owner's clock in Morocco, which is plain UTC since 2026-09-20...
	made := time.Date(2027, 7, 1, 15, 45, 12, 0, time.UTC)
	client.TravelTo(made)

	browser.PostJSON("/electricity", electricityInput(map[string]any{"confirm": true}))
	september := latestElectricity(t, client)
	if want := moroccanReference(t, made); september.Reference != want {
		t.Errorf("the reference is %s, want %s", september.Reference, want)
	}

	// The next one is made in the same second, so it gets the second after...
	browser.PostJSON("/electricity", electricityInput(map[string]any{"month": 10, "current_index": 90_000, "household": 90_000, "read_on": "2026-10-31"}))
	october := latestElectricity(t, client)
	if want := moroccanReference(t, made.Add(time.Second)); october.Reference != want {
		t.Errorf("the second reference is %s, want %s", october.Reference, want)
	}

	// It stays the same when the receipt is changed later...
	client.TravelTo(time.Date(2027, 8, 2, 9, 0, 0, 0, time.UTC))
	page := fmt.Sprintf("/electricity/%d", october.ID)
	browser.PatchJSON(page, electricityInput(map[string]any{"month": 10, "current_index": 91_000, "household": 91_000, "read_on": "2026-10-31"})).
		AssertRedirect(page)
	browser.Get(page).AssertProp("statement.reference", october.Reference)
	browser.Get("/electricity").AssertProp("statements.1.reference", september.Reference)

	// Another user has their own, which are numbered apart from this one...
	other := client.Create(factories.User)
	client.TravelTo(time.Date(2027, 7, 1, 23, 30, 0, 0, time.UTC))
	client.ActingAs(&other).PostJSON("/electricity", electricityInput(nil))
	if got, want := latestElectricity(t, client).Reference, moroccanReference(t, time.Date(2027, 7, 1, 23, 30, 0, 0, time.UTC)); got != want {
		t.Errorf("the reference near midnight is %s, want %s", got, want)
	}
}

func TestSearchFindsElectricityReceipts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)
	client.TravelTo(time.Date(2027, 7, 1, 15, 45, 12, 0, time.UTC))

	browser.PostJSON("/electricity", electricityInput(nil))
	statement := latestElectricity(t, client)
	stranger := client.Create(factories.User)
	client.ActingAs(&stranger).PostJSON("/electricity", electricityInput(nil))

	label := "Electricity: " + statement.Reference + ", September 2026"
	assertFinds(t, browser, "20270701", label)
	assertFinds(t, browser, "sayda september", label)
	browser.GetJSON("/search?q=20270701").AssertJSONPath("11.entries.0.url", fmt.Sprintf("/electricity/%d", statement.ID))
}

// moroccanReference is the clock in Morocco at that moment, written as the reference is.
func moroccanReference(t *testing.T, at time.Time) string {
	t.Helper()
	zone, err := time.LoadLocation("Africa/Casablanca")
	if err != nil {
		t.Fatal(err)
	}
	return at.In(zone).Format("20060102150405")
}

// The owner types the total of the household's bill and the index of the sub-meter, and the receipt is what she owes.
func TestTheHouseholdBillGivesTheReceiptOfOctober(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	october := electricityInput(map[string]any{
		"month":            10,
		"current_index":    85_000,
		"household_mode":   "bill",
		"household_bill":   37_800,
		"household":        nil,
		"read_on":          "2026-10-31",
		"previous_read_on": "2026-09-30",
	})

	browser.PostJSON("/electricity/preview", october).
		AssertOK().
		AssertJSONPath("household", 272_000).
		AssertJSONPath("household_source.bill", 37_800).
		AssertJSONPath("household_source.computed", 37_800).
		AssertJSONPath("household_source.difference", 0).
		AssertJSONPath("household_source.exact", true).
		AssertJSONPath("tranche", 4).
		AssertJSONPath("tppan.amount", 1945).
		AssertJSONPath("fixed.amount", 1077).
		AssertJSONPath("total", 12947)
	client.AssertDatabaseCount("electricity_statements", 0)

	browser.PostJSON("/electricity", october)
	statement := latestElectricity(t, client)
	if statement.Total != 12947 || statement.Household != 272_000 || statement.HouseholdMode != "bill" ||
		statement.HouseholdBill == nil || *statement.HouseholdBill != 37_800 {
		t.Errorf("the receipt is %d for %d Wh, %s %v", statement.Total, statement.Household, statement.HouseholdMode, statement.HouseholdBill)
	}

	// The same month with the consumption typed in is the same receipt, and keeps no bill...
	page := fmt.Sprintf("/electricity/%d", statement.ID)
	typed := electricityInput(map[string]any{
		"month": 10, "current_index": 85_000, "household": 272_000, "read_on": "2026-10-31", "previous_read_on": "2026-09-30",
	})
	browser.PatchJSON(page, typed).AssertRedirect(page)
	statement = latestElectricity(t, client)
	if statement.Total != 12947 || statement.HouseholdMode != "kwh" || statement.HouseholdBill != nil {
		t.Errorf("the typed receipt is %d, %s %v", statement.Total, statement.HouseholdMode, statement.HouseholdBill)
	}

	// ...and a bill of another month is worked out again when it's changed.
	october["household_bill"] = 40_000
	browser.PatchJSON(page, october)
	statement = latestElectricity(t, client)
	if statement.HouseholdMode != "bill" || statement.Household <= 272_000 || statement.Total <= 12947 {
		t.Errorf("a bigger bill gave %d Wh and %d", statement.Household, statement.Total)
	}
	browser.Get(page).
		AssertProp("statement.household_mode", "bill").
		AssertProp("statement.household_bill", 40_000)
}

func TestTheHouseholdBillIsChecked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)
	bill := func(values map[string]any) map[string]any {
		input := map[string]any{"household_mode": "bill", "household_bill": 37_800, "household": nil, "month": 10, "read_on": "2026-10-31", "current_index": 85_000, "previous_read_on": "2026-09-30"}
		for key, value := range values {
			input[key] = value
		}

		return electricityInput(input)
	}

	// Under the fixed fees, which are on every bill, or the consumption of the sub-meter...
	browser.PostJSON("/electricity/preview", bill(map[string]any{"household_bill": 2_150})).AssertInvalid("household_bill")
	browser.PostJSON("/electricity/preview", bill(map[string]any{"household_bill": 9_000})).AssertInvalid("household_bill")
	browser.PostJSON("/electricity", bill(map[string]any{"household_bill": 2_150})).AssertInvalid("household_bill")

	browser.PostJSON("/electricity/preview", bill(map[string]any{"household_bill": nil})).AssertInvalid("household_bill")
	browser.PostJSON("/electricity/preview", bill(map[string]any{"household_bill": -1})).AssertInvalid("household_bill")
	browser.PostJSON("/electricity/preview", bill(map[string]any{"household_mode": "guess"})).AssertInvalid("household_mode")
	browser.PostJSON("/electricity/preview", bill(map[string]any{"household_mode": "kwh", "household": nil})).AssertInvalid("household")

	// A bill that isn't used is left alone in the other mode...
	browser.PostJSON("/electricity/preview", electricityInput(map[string]any{"household_bill": 1})).AssertOK().AssertJSONPath("household_source", nil)
	client.AssertDatabaseCount("electricity_statements", 0)
}
