package loans

import (
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	Type models.LoanType `json:"type"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Type, rule.In(models.LoanTypes...)),
	)
}

type SaveLoan struct {
	Type   models.LoanType `json:"type"`
	Name   string          `json:"name"`
	Amount int64           `json:"amount"`
	Date   date.Date       `json:"date"`
	DueOn  *date.Date      `json:"due_on"`
	Note   *string         `json:"note"`
}

func (f *SaveLoan) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Type, rule.Required, rule.In(models.LoanTypes...)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Amount, rule.Required, rule.Message(rule.Between(1, models.MaxAmount), "Write an amount above zero.")),
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.DueOn, rule.AfterOrEqual(&f.Date)).Label("due date"),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

func (f *SaveLoan) fill(loan *models.Loan) {
	loan.Type = f.Type
	loan.Name = f.Name
	loan.Amount = f.Amount
	loan.Date = f.Date
	loan.DueOn = f.DueOn
	loan.Note = f.Note
}

func Index(r *web.Request) *web.Response {
	filters := Filters{Type: models.Lent}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	loans, err := model.Related[models.Loan](models.CurrentUser(r), "loans").
		With("payments").
		WhereEq("type", filters.Type).
		OrderByDesc("date").OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Credits and debts"})

	return inertia.Render("loans/Index", inertia.Props{"type": filters.Type, "loans": loans})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveLoan]()
	if err != nil {
		return web.Fail(err)
	}

	organization, err := actions.FindOrganization(r, models.SelfEmployed)
	if err != nil {
		return web.Fail(err)
	}

	var loan models.Loan
	form.fill(&loan)

	if err := model.CreateRelated(r, &organization, "loans", &loan); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", loan.Type.Label()+" added")

	return web.RedirectRoute("loans.index", "type", loan.Type)
}

func Edit(r *web.Request) *web.Response {
	loan, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: loan.Name})

	return inertia.Render("loans/Edit", inertia.Props{"loan": loan})
}

func Update(r *web.Request) *web.Response {
	loan, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveLoan]()
	if err != nil {
		return web.Fail(err)
	}

	var invalid validation.Errors
	if form.Amount < loan.Paid() {
		invalid.Add("amount", "More than this is already paid back.")
	}
	if slices.ContainsFunc(loan.Payments, func(p models.LoanPayment) bool { return p.Date.Before(form.Date) }) {
		invalid.Add("date", "There's a payment before this date.")
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	form.fill(&loan)

	if err := model.Save(r, &loan); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", loan.Type.Label()+" saved")

	return web.RedirectRoute("loans.edit", "loan", loan.ID)
}

func Destroy(r *web.Request) *web.Response {
	loan, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &loan); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", loan.Type.Label()+" deleted")

	return web.RedirectRoute("loans.index", "type", loan.Type)
}

func find(r *web.Request) (models.Loan, error) {
	return model.Related[models.Loan](models.CurrentUser(r), "loans").
		WithQuery("payments", func(q *model.Builder[models.LoanPayment]) *model.Builder[models.LoanPayment] {
			return q.OrderByDesc("date").OrderByDesc("id")
		}).
		FromRoute(r, "loan")
}
