package transactions

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/models"
)

// Add saves a new transaction with the rules of the form, for a caller without a page, like the MCP server. The user
// comes from ctx, data has the fields that the caller filled in, and what fails the rules is returned by field.
func Add(ctx context.Context, form *SaveTransaction, data map[string]any) (models.Transaction, validation.Errors, error) {
	transaction, failed, err := Check(ctx, form, data)
	if err != nil || len(failed) > 0 {
		return transaction, failed, err
	}

	return transaction, nil, model.CreateRelated(ctx, &form.organization, &transaction, "transactions")
}

// Check is Add without saving: the transaction that the form would make.
func Check(ctx context.Context, form *SaveTransaction, data map[string]any) (models.Transaction, validation.Errors, error) {
	var transaction models.Transaction

	rules, err := form.rules(ctx)
	if err != nil {
		return transaction, nil, err
	}

	failed, err := validation.Validator{Rules: rules}.Validate(ctx, validation.Input{Target: form, Data: data})
	if err != nil || len(failed) > 0 {
		return transaction, failed, err
	}

	form.fill(&transaction)

	return transaction, nil, nil
}
