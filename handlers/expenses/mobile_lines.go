package expenses

import (
	"context"
	"net/http"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

// MobileUpdate replaces one line of the sheet.
func MobileUpdate(r *web.Request) *web.Response {
	line, err := r.Validate[models.ExpenseLine]()
	if err != nil {
		return web.Fail(err)
	}
	line.ID = r.PathValue("line")

	return changeLine(r, &line)
}

func MobileDestroy(r *web.Request) *web.Response { return changeLine(r, nil) }

func changeLine(r *web.Request, next *models.ExpenseLine) *web.Response {
	organization, year, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	var sheet mobileSheet
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.Organization]().WhereEq("id", organization.ID).LockForUpdate().First(ctx); err != nil {
			return err
		}
		lines, err := linesOf(ctx, &organization, int(year))
		if err != nil {
			return err
		}
		i := slices.IndexFunc(lines, func(l models.ExpenseLine) bool { return l.ID == r.PathValue("line") })
		if i < 0 {
			return &web.Error{Status: http.StatusNotFound}
		}
		before := lines[i].Amounts
		var after []int64
		if next == nil {
			lines = slices.Delete(lines, i, i+1)
		} else {
			lines[i], after = *next, next.Amounts
		}

		if sheet, err = sheetOf(ctx, &organization, int(year), lines); err != nil {
			return err
		}
		for _, month := range sheet.LockedMonths {
			if amountAt(before, month-1) != amountAt(after, month-1) {
				return &web.InputError{Fields: validation.Errors{{Field: "amounts", Messages: []string{
					time.Month(month).String() + " is locked, so its amount can't change.",
				}}}}
			}
		}

		_, _, err = model.UpdateOrCreate[models.ExpenseSheet](ctx,
			db.Values{"organization_id": organization.ID, "year": year},
			db.Values{"lines": db.NewJSON(sheet.Lines)},
		)

		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(sheet)
}

func amountAt(amounts []int64, i int) int64 {
	if i < len(amounts) {
		return amounts[i]
	}

	return 0
}
