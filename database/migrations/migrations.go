package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_03_111727_create_passkeys_table", Run: createPasskeysTable},
	{Name: "2026_12_03_135204_add_avatar_path_to_users_table", Run: addAvatarPathToUsersTable},
	{Name: "2026_12_03_141839_create_alerts_table", Run: createAlertsTable},
	{Name: "2026_12_03_170412_create_organizations_table", Run: createOrganizationsTable},
	{Name: "2026_12_03_170413_create_documents_table", Run: createDocumentsTable},
	{Name: "2026_12_04_003707_create_logins_table", Run: createLoginsTable},
	{Name: "2026_12_04_114502_create_monitor_checks_table", Run: createMonitorChecksTable},
	{Name: "2026_12_04_143000_create_invoice_designs_table", Run: createInvoiceDesignsTable},
	{Name: "2026_12_04_160000_add_invoice_details_to_organizations_table", Run: addInvoiceDetailsToOrganizationsTable},
	{Name: "2026_12_04_165902_create_clients_table", Run: createClientsTable},
	{Name: "2026_12_04_180018_create_expense_sheets_table", Run: createExpenseSheetsTable},
	{Name: "2026_12_04_184601_create_loans_table", Run: createLoansTable},
	{Name: "2026_12_04_184603_create_loan_payments_table", Run: createLoanPaymentsTable},
	{Name: "2026_12_04_203608_create_accounts_table", Run: createAccountsTable},
	{Name: "2026_12_04_211316_create_incomes_table", Run: createIncomesTable},
	{Name: "2026_12_04_211319_create_declarations_table", Run: createDeclarationsTable},
	{Name: "2026_12_04_212959_add_status_to_clients_table", Run: addStatusToClientsTable},
	{Name: "2026_12_04_221146_create_invoices_table", Run: createInvoicesTable},
	{Name: "2026_12_05_101500_add_papers_to_declarations_table", Run: addPapersToDeclarationsTable},
	{Name: "2026_12_05_140000_add_lines_to_invoices_table", Run: addLinesToInvoicesTable},
	{Name: "2026_12_05_180000_create_transactions_table", Run: createTransactionsTable},
	{Name: "2026_12_05_180001_create_locked_months_table", Run: createLockedMonthsTable},
	{Name: "2026_12_05_180002_create_filings_table", Run: createFilingsTable},
	{Name: "2026_12_05_200000_add_stamp_to_organizations_table", Run: addStampToOrganizationsTable},
}
