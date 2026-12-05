package seeders

import laravel "go.laravel.com"

var All = []laravel.Seeder{
	{Name: "users", Run: users},
	{Name: "expenses", Run: expenses},
	{Name: "loans", Run: loans},
	{Name: "clients", Run: clients},
	{Name: "invoices", Run: invoices},
}
