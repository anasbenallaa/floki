package data

import "embed"

// Files has the exports of the old Console app that the console seeders import:
// income.json, expenses.json, llc.json and loans.json.
//
//go:embed income.json expenses.json llc.json loans.json
var Files embed.FS
