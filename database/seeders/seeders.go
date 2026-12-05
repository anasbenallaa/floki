package seeders

import laravel "go.laravel.com"

var All = []laravel.Seeder{
	{Name: "users", Run: users},
	{Name: "expenses", Run: expenses},
	{Name: "loans", Run: loans},
	{Name: "clients", Run: clients},
	{Name: "invoices", Run: invoices},
	{Name: "console-clients", Run: consoleClients},
	{Name: "console-income", Run: consoleIncomes},
	{Name: "console-expenses", Run: consoleExpensesSeeder},
	{Name: "console-llc", Run: consoleLLCSeeder},
	{Name: "console-loans", Run: consoleLoansSeeder},
	{Name: "console", Run: console},
}
