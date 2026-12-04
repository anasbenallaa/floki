package factories

import (
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var ExpenseSheet = factory.New(func(fake *factory.Faker) models.ExpenseSheet {
	return models.ExpenseSheet{
		Year: 2026,
		Lines: db.NewJSON([]models.ExpenseLine{{
			ID:      uuid.New().String(),
			Type:    models.VariableExpense,
			Name:    fake.Word(),
			Amounts: make([]int64, 12),
		}}),
	}
})
