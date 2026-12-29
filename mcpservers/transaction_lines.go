package mcpservers

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

func TransactionLines(ctx context.Context, t models.Transaction) ([]Line, error) {
	llc, err := actions.FindOrganization(ctx, models.LLC)
	if err != nil {
		return nil, err
	}
	accounts, err := actions.FindAccounts(ctx, &llc)
	if err != nil {
		return nil, err
	}

	accountName := func(id *int64) string {
		for _, account := range accounts {
			if id != nil && account.ID == *id {
				return account.Name
			}
		}

		return "Paid by you personally"
	}

	kinds := map[models.TransactionType]string{
		models.MoneyIn: "Money in", models.MoneyOut: "Money out", models.Transfer: "Transfer",
	}
	lines := []Line{
		{"Type", kinds[t.Type]},
		{"Date", t.Date.Format("2 Jan 2006")},
		{"Amount", amount(t.Amount, t.Currency)},
	}
	add := func(label, value string) {
		if value != "" {
			lines = append(lines, Line{label, value})
		}
	}

	if t.Type == models.Transfer {
		add("From", accountName(t.AccountID))
		add("To", accountName(t.ToAccountID))
		for _, account := range accounts {
			if t.ToAccountID != nil && account.ID == *t.ToAccountID && t.ToAmount != nil {
				add("Amount received", amount(*t.ToAmount, account.Currency))
			}
		}
	} else {
		add("Account", accountName(t.AccountID))
		category := "None"
		for _, known := range models.Categories {
			if t.Category != nil && known.Value == *t.Category {
				category = known.Label
			}
		}
		add("Category", category)

		if t.ClientID != nil {
			client, err := model.Query[models.Client]().WhereEq("user_id", models.CurrentUser(ctx).ID).
				WhereEq("id", *t.ClientID).Get(ctx)
			if err != nil {
				return nil, err
			}
			for _, found := range client {
				add("Client", found.Name)
			}
		} else if t.Counterparty != nil {
			add("Name", *t.Counterparty)
		}
	}

	if t.Fee != 0 {
		add("Fee", amount(t.Fee, t.Currency))
	}
	if t.Description != nil {
		add("Description", *t.Description)
	}
	if t.Note != nil {
		add("Note", *t.Note)
	}
	if t.Currency != "USD" && t.Currency != "MAD" {
		add("Rate", "1 "+t.Currency+" = "+strconv.FormatFloat(t.USDRate, 'f', -1, 64)+" USD")
	}
	add("Dirham rate", "1 USD = "+strconv.FormatFloat(t.MADRate, 'f', -1, 64)+" MAD")
	if t.IsDraft {
		add("Draft", "Yes")
	}

	return lines, nil
}

func amount(cents int64, currency string) string {
	return fmt.Sprintf("%d.%02d %s", cents/100, cents%100, strings.ToUpper(currency))
}
