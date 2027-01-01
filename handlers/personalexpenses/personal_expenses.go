package personalexpenses

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const (
	defaultCurrency = "MAD"
	casablancaTZ    = "Africa/Casablanca"
	maxRecentLabels = 12
)

// SavePersonalExpense validates creating or updating a daily personal expense.
type SavePersonalExpense struct {
	Date   string  `json:"date"`
	Label  string  `json:"label"`
	Amount int64   `json:"amount"`
	Note   *string `json:"note"`
}

func (f *SavePersonalExpense) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Required, rule.Max(100)),
		rule.Field(&f.Amount, rule.Required, rule.Message(rule.Between(1, models.MaxPrice), "Write an amount above zero.")),
		rule.Field(&f.Note, rule.Max(500)),
	)
}

func (f *SavePersonalExpense) parse(ctx context.Context, fallback *date.Date) (date.Date, string, *string, error) {
	label := strings.TrimSpace(f.Label)
	if label == "" {
		return date.Date{}, "", nil, &web.InputError{
			Fields: validation.Errors{{Field: "label", Messages: []string{"The label field is required."}}},
		}
	}

	var parsed date.Date
	rawDate := strings.TrimSpace(f.Date)
	if rawDate == "" {
		if fallback != nil {
			parsed = *fallback
		} else {
			parsed = Today(ctx)
		}
	} else {
		var err error
		parsed, err = date.Parse(rawDate)
		if err != nil {
			return date.Date{}, "", nil, &web.InputError{
				Fields: validation.Errors{{Field: "date", Messages: []string{"Use a valid YYYY-MM-DD date."}}},
			}
		}
	}

	var note *string
	if f.Note != nil {
		trimmed := strings.TrimSpace(*f.Note)
		if trimmed != "" {
			note = &trimmed
		}
	}

	return parsed, label, note, nil
}

// DayGroup holds one calendar day's entries and daily total (in cents).
type DayGroup struct {
	Date    date.Date                `json:"date"`
	Total   int64                    `json:"total"`
	Entries []models.PersonalExpense `json:"entries"`
}

// MonthSummary is the grouped monthly view returned to both web and mobile.
type MonthSummary struct {
	Year         int        `json:"year"`
	Month        int        `json:"month"`
	FirstYear    int        `json:"first_year"`
	LastYear     int        `json:"last_year"`
	Today        date.Date  `json:"today"`
	Currency     string     `json:"currency"`
	Total        int64      `json:"total"`
	Count        int        `json:"count"`
	Days         []DayGroup `json:"days"`
	RecentLabels []string   `json:"recent_labels"`
}

// Today returns the current calendar date in Africa/Casablanca.
func Today(ctx context.Context) date.Date {
	now := date.Now(ctx)
	if loc, err := time.LoadLocation(casablancaTZ); err == nil {
		now = now.In(loc)
	}
	return date.Date{Year: now.Year(), Month: now.Month(), Day: now.Day()}
}

// Index redirects /expenses/personal to the current month in Africa/Casablanca.
func Index(r *web.Request) *web.Response {
	today := Today(r)
	return web.RedirectRoute("expenses.personal.show", "year", today.Year, "month", int(today.Month))
}

// Show renders the monthly daily personal expenses page.
func Show(r *web.Request) *web.Response {
	year, month, err := pathYearMonth(r)
	if err != nil {
		return web.Fail(err)
	}

	summary, err := BuildMonthSummary(r, models.CurrentUser(r), year, month)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Personal expenses"})

	return inertia.Render("expenses/Personal", inertia.Props{
		"year":         summary.Year,
		"month":        summary.Month,
		"firstYear":    summary.FirstYear,
		"lastYear":     summary.LastYear,
		"today":        summary.Today,
		"currency":     summary.Currency,
		"total":        summary.Total,
		"count":        summary.Count,
		"days":         summary.Days,
		"recentLabels": summary.RecentLabels,
	})
}

// Store creates a personal expense entry from the web UI.
func Store(r *web.Request) *web.Response {
	entry, err := createFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Expense added")
	return web.RedirectRoute("expenses.personal.show", "year", entry.Date.Year, "month", int(entry.Date.Month))
}

// Update modifies a personal expense entry from the web UI.
func Update(r *web.Request) *web.Response {
	entry, err := updateFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Expense updated")
	return web.RedirectRoute("expenses.personal.show", "year", entry.Date.Year, "month", int(entry.Date.Month))
}

// Destroy deletes a personal expense entry from the web UI.
func Destroy(r *web.Request) *web.Response {
	entry, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &entry); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Expense deleted")
	return web.RedirectRoute("expenses.personal.show", "year", entry.Date.Year, "month", int(entry.Date.Month))
}

// MobileIndex returns the monthly grouped personal expenses JSON for /api/v1/expenses/personal.
func MobileIndex(r *web.Request) *web.Response {
	year, month, err := queryYearMonth(r)
	if err != nil {
		return web.Fail(err)
	}

	summary, err := BuildMonthSummary(r, models.CurrentUser(r), year, month)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(summary)
}

// MobileStore creates a personal expense entry via /api/v1/expenses/personal.
func MobileStore(r *web.Request) *web.Response {
	entry, err := createFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(entry)
}

// MobileUpdate updates a personal expense entry via /api/v1/expenses/personal/{expense}.
func MobileUpdate(r *web.Request) *web.Response {
	entry, err := updateFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(entry)
}

// MobileDestroy deletes a personal expense entry via /api/v1/expenses/personal/{expense}.
func MobileDestroy(r *web.Request) *web.Response {
	entry, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &entry); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// BuildMonthSummary loads a user's personal expenses for a given year/month and groups them by day (newest first).
func BuildMonthSummary(ctx context.Context, user *models.User, year, month int) (MonthSummary, error) {
	today := Today(ctx)
	start := date.Date{Year: year, Month: time.Month(month), Day: 1}
	lastDay := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
	end := date.Date{Year: year, Month: time.Month(month), Day: lastDay}

	entries, err := model.Related[models.PersonalExpense](user, "personal_expenses").
		Where("date", ">=", start).
		Where("date", "<=", end).
		OrderByDesc("date").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return MonthSummary{}, err
	}

	days := make([]DayGroup, 0)
	var monthTotal int64
	for _, entry := range entries {
		monthTotal += entry.Amount
		if len(days) == 0 || days[len(days)-1].Date != entry.Date {
			days = append(days, DayGroup{
				Date:    entry.Date,
				Total:   entry.Amount,
				Entries: []models.PersonalExpense{entry},
			})
		} else {
			last := &days[len(days)-1]
			last.Total += entry.Amount
			last.Entries = append(last.Entries, entry)
		}
	}

	recentLabels, err := recentLabelsFor(ctx, user)
	if err != nil {
		return MonthSummary{}, err
	}

	return MonthSummary{
		Year:         year,
		Month:        month,
		FirstYear:    models.FirstYear,
		LastYear:     today.Year + 1,
		Today:        today,
		Currency:     defaultCurrency,
		Total:        monthTotal,
		Count:        len(entries),
		Days:         days,
		RecentLabels: recentLabels,
	}, nil
}

func recentLabelsFor(ctx context.Context, user *models.User) ([]string, error) {
	recent, err := model.Related[models.PersonalExpense](user, "personal_expenses").
		OrderByDesc("date").
		OrderByDesc("id").
		Limit(100).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]struct{}, maxRecentLabels)
	labels := make([]string, 0, maxRecentLabels)
	for _, item := range recent {
		key := strings.ToLower(strings.TrimSpace(item.Label))
		if key == "" {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		labels = append(labels, item.Label)
		if len(labels) >= maxRecentLabels {
			break
		}
	}

	return labels, nil
}

func createFromRequest(r *web.Request) (models.PersonalExpense, error) {
	form, err := r.Validate[SavePersonalExpense]()
	if err != nil {
		return models.PersonalExpense{}, err
	}

	parsedDate, label, note, err := form.parse(r, nil)
	if err != nil {
		return models.PersonalExpense{}, err
	}

	entry := models.PersonalExpense{
		Date:   parsedDate,
		Label:  label,
		Amount: form.Amount,
		Note:   note,
	}
	if err := model.CreateRelated(r, models.CurrentUser(r), &entry, "personal_expenses"); err != nil {
		return models.PersonalExpense{}, err
	}

	return entry, nil
}

func updateFromRequest(r *web.Request) (models.PersonalExpense, error) {
	entry, err := find(r)
	if err != nil {
		return models.PersonalExpense{}, err
	}

	form, err := r.Validate[SavePersonalExpense]()
	if err != nil {
		return models.PersonalExpense{}, err
	}

	parsedDate, label, note, err := form.parse(r, &entry.Date)
	if err != nil {
		return models.PersonalExpense{}, err
	}

	entry.Date = parsedDate
	entry.Label = label
	entry.Amount = form.Amount
	entry.Note = note

	if err := model.Save(r, &entry); err != nil {
		return models.PersonalExpense{}, err
	}

	return entry, nil
}

func find(r *web.Request) (models.PersonalExpense, error) {
	id, err := r.PathInt("expense")
	if err != nil {
		return models.PersonalExpense{}, err
	}

	return model.Related[models.PersonalExpense](models.CurrentUser(r), "personal_expenses").
		WhereEq("id", id).
		First(r)
}

func pathYearMonth(r *web.Request) (int, int, error) {
	year, err := r.PathInt("year")
	if err != nil {
		return 0, 0, err
	}
	month, err := r.PathInt("month")
	if err != nil {
		return 0, 0, err
	}

	today := Today(r)
	if year < models.FirstYear || year > int64(today.Year+1) || month < 1 || month > 12 {
		return 0, 0, &web.Error{Status: http.StatusNotFound}
	}

	return int(year), int(month), nil
}

type monthQuery struct {
	Year  int `json:"year"`
	Month int `json:"month"`
}

func queryYearMonth(r *web.Request) (int, int, error) {
	today := Today(r)
	q := monthQuery{Year: today.Year, Month: int(today.Month)}
	if err := r.QueryInto(&q); err != nil {
		return 0, 0, err
	}

	if q.Year < models.FirstYear || q.Year > today.Year+1 || q.Month < 1 || q.Month > 12 {
		return 0, 0, &web.Error{Status: http.StatusNotFound}
	}

	return q.Year, q.Month, nil
}
