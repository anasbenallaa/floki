package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func loanInput(values map[string]any) map[string]any {
	loan := map[string]any{"type": "lent", "name": "Sara", "amount": 100000, "date": "2026-03-10", "due_on": "", "note": ""}
	for key, value := range values {
		loan[key] = value
	}

	return loan
}

func TestLoansNeedAVerifiedUser(t *testing.T) {
	client := tests.New(t)

	client.Get("/loans").AssertRedirect("/login")

	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })
	client.ActingAs(&user).Get("/loans").AssertRedirect("/email/verify")
}

func TestCreditsAndDebtsAreListedApart(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.PostJSON("/loans", loanInput(map[string]any{"due_on": "2026-06-01", "note": "For a car"})).
		AssertRedirect("/loans?type=lent")
	browser.PostJSON("/loans", loanInput(map[string]any{"type": "borrowed", "name": "Bank"})).
		AssertRedirect("/loans?type=borrowed")

	browser.Get("/loans").
		AssertInertia("loans/Index").
		AssertProp("type", "lent").
		AssertProp("loans.0.name", "Sara").
		AssertProp("loans.0.amount", 100000).
		AssertProp("loans.0.date", "2026-03-10").
		AssertProp("loans.0.due_on", "2026-06-01").
		AssertProp("loans.0.note", "For a car").
		AssertProp("loans.0.payments", []any{}).
		AssertPropMissing("loans.1")
	browser.Get("/loans?type=borrowed").
		AssertProp("type", "borrowed").
		AssertProp("loans.0.name", "Bank").
		AssertPropMissing("loans.1")
}

func TestLoansAreChecked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for field, value := range map[string]any{"type": "given", "name": " ", "amount": -5, "date": "soon", "due_on": "2026-03-09"} {
		client.ActingAs(&user).
			PostJSON("/loans", loanInput(map[string]any{field: value})).
			AssertInvalid(field)
	}

	for _, amount := range []any{nil, 0} {
		client.ActingAs(&user).
			PostJSON("/loans", loanInput(map[string]any{"amount": amount})).
			AssertInvalid("amount")
	}

	client.AssertDatabaseCount("loans", 0)
}

func TestPaymentsPayBackALoan(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	loan := client.Create(factories.Loan.For("organization", factories.Organization.State(factories.SelfEmployed).For("user", &user)))
	page := fmt.Sprintf("/loans/%d", loan.ID)
	browser := client.ActingAs(&user)

	pay := func(amount any, date string) *webtest.Response {
		return browser.PostJSON(page+"/payments", map[string]any{"amount": amount, "date": date, "note": "Cash"})
	}

	browser.Get(page).AssertProp("loan.payments", []any{})
	pay(30000, "2026-05-02").AssertRedirect(page)
	pay(20000, "2026-04-01").AssertRedirect(page)
	pay(50001, "2026-06-01").AssertInvalid("amount")
	pay(0, "2026-06-01").AssertInvalid("amount")
	pay(50000, "2026-03-09").AssertInvalid("date")

	browser.Get(page).
		AssertInertia("loans/Edit").
		AssertProp("loan.amount", 100000).
		AssertProp("loan.payments.0.amount", 30000).
		AssertProp("loan.payments.0.date", "2026-05-02").
		AssertProp("loan.payments.0.note", "Cash").
		AssertProp("loan.payments.1.amount", 20000).
		AssertPropMissing("loan.payments.2")

	pay(50000, "2026-06-01").AssertRedirect(page)
	pay(1, "2026-06-01").AssertInvalid("amount")
}

func TestLoansCanBeChangedAndDeleted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	loan := client.Create(factories.Loan.For("organization", factories.Organization.State(factories.SelfEmployed).For("user", &user)))
	payment := client.Create(factories.LoanPayment.For("loan", &loan))
	page := fmt.Sprintf("/loans/%d", loan.ID)
	browser := client.ActingAs(&user)

	browser.PatchJSON(page, loanInput(map[string]any{"amount": 9999})).AssertInvalid("amount")
	browser.PatchJSON(page, loanInput(map[string]any{"date": "2026-04-06"})).AssertInvalid("date")
	browser.PatchJSON(page, loanInput(map[string]any{"amount": 10000, "date": "2026-04-05", "name": "Omar"})).
		AssertProp("loan.name", "Omar").
		AssertProp("loan.amount", 10000).
		AssertProp("loan.date", "2026-04-05")

	browser.Get(page)
	browser.Delete(fmt.Sprintf("%s/payments/%d", page, payment.ID)).AssertRedirect(page)
	client.AssertDatabaseCount("loan_payments", 0)

	client.Create(factories.LoanPayment.For("loan", &loan))
	browser.Delete(page).AssertRedirect("/loans?type=lent")
	client.AssertDatabaseCount("loans", 0)
	client.AssertDatabaseCount("loan_payments", 0)
}

func TestLoansOfOthersCantBeOpened(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	own := client.Create(factories.Loan.For("organization", factories.Organization.State(factories.SelfEmployed).For("user", &user)))
	loan := client.Create(factories.Loan.For("organization", factories.Organization.State(factories.SelfEmployed).For("user", factories.User)))
	payment := client.Create(factories.LoanPayment.For("loan", &loan))
	page := fmt.Sprintf("/loans/%d", loan.ID)
	browser := client.ActingAs(&user)

	browser.Get(page).AssertNotFound()
	browser.PatchJSON(page, loanInput(nil)).AssertNotFound()
	browser.Delete(page).AssertNotFound()
	browser.PostJSON(page+"/payments", map[string]any{"amount": 1, "date": "2026-04-01"}).AssertNotFound()
	browser.Delete(fmt.Sprintf("/loans/%d/payments/%d", own.ID, payment.ID)).AssertNotFound()

	client.AssertDatabaseCount("loans", 2)
	client.AssertDatabaseCount("loan_payments", 1)
}

func TestSelfEmployedExpensesCountCreditsAndDebts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))

	on := func(year int, month time.Month) date.Date { return date.Date{Year: year, Month: month, Day: 31} }
	create := func(kind models.LoanType, amount int64, day date.Date, payments ...models.LoanPayment) {
		loan := client.Create(factories.Loan.For("organization", &organization), func(l *models.Loan) {
			l.Type, l.Amount, l.Date = kind, amount, day
		})
		for _, payment := range payments {
			client.Create(factories.LoanPayment.For("loan", &loan), func(p *models.LoanPayment) {
				p.Amount, p.Date = payment.Amount, payment.Date
			})
		}
	}

	create(models.Lent, 100000, on(2026, time.January),
		models.LoanPayment{Amount: 30000, Date: on(2026, time.March)},
		models.LoanPayment{Amount: 70000, Date: on(2027, time.January)})
	create(models.Lent, 5000, on(2025, time.December), models.LoanPayment{Amount: 5000, Date: on(2026, time.March)})
	create(models.Borrowed, 80000, on(2026, time.March), models.LoanPayment{Amount: 20000, Date: on(2026, time.December)})

	browser := client.ActingAs(&user)
	browser.Get("/expenses/self-employed/2026").
		AssertProp("loans.lent", []int{100000, 0, -35000, 0, 0, 0, 0, 0, 0, 0, 0, 0}).
		AssertProp("loans.borrowed", []int{0, 0, -80000, 0, 0, 0, 0, 0, 0, 0, 0, 20000})
	browser.Get("/expenses/self-employed/2027").
		AssertProp("loans.lent", []int{-70000, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}).
		AssertProp("loans.borrowed", make([]int, 12))
	browser.Get("/expenses/llc/2026").AssertPropMissing("loans")
}

func TestSearchFindsCreditsAndDebts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	named := func(name string) func(*models.Loan) { return func(l *models.Loan) { l.Name = name } }
	loan := client.Create(factories.Loan.For("organization", factories.Organization.State(factories.SelfEmployed).For("user", &user)), named("Sara Amrani"))
	client.Create(factories.Loan.For("organization", factories.Organization.State(factories.SelfEmployed).For("user", factories.User)), named("Sara Other"))
	browser := client.ActingAs(&user)

	assertFinds(t, browser, "sara", "Credits and debts: Sara Amrani, Credit")
	browser.GetJSON("/search?q=lent+sara").AssertJSONPath("10.entries.0.url", fmt.Sprintf("/loans/%d", loan.ID))
}
