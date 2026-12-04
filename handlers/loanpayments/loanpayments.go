package loanpayments

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewLoanPayment struct {
	Amount int64     `json:"amount"`
	Date   date.Date `json:"date"`
	Note   *string   `json:"note"`
}

func (f *NewLoanPayment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required, rule.Message(rule.Between(1, models.MaxAmount), "Write an amount above zero.")),
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	loan, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewLoanPayment]()
	if err != nil {
		return web.Fail(err)
	}

	var invalid validation.Errors
	if form.Amount > loan.Amount-loan.Paid() {
		invalid.Add("amount", "This is more than what's left.")
	}
	if form.Date.Before(loan.Date) {
		invalid.Add("date", "The money was "+string(loan.Type)+" after this date.")
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	err = model.CreateRelated(r, &loan, "payments", &models.LoanPayment{
		Amount: form.Amount,
		Date:   form.Date,
		Note:   form.Note,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Payment added")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	loan, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	payment, err := model.Related[models.LoanPayment](&loan, "payments").FromRoute(r, "payment")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &payment); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Payment deleted")

	return web.Back()
}

func find(r *web.Request) (models.Loan, error) {
	return model.Related[models.Loan](models.CurrentUser(r), "loans").With("payments").FromRoute(r, "loan")
}
