package data

import "embed"

// Files has the exports of the old Console app that the console seeders import:
// income.json, expenses.json and llc.json.
//
//go:embed income.json expenses.json llc.json
var Files embed.FS
