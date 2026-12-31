package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/stripe"
)

const (
	// A Stripe payout transfer written by hand or by Wise may be a few days away from Stripe's arrival date.
	stripePayoutMatchDays = 5
)

// Only one Stripe webhook runs at a time, so simultaneous deliveries of the same event don't double-add.
var stripeSyncing sync.Mutex

// HandleStripeWebhook verifies the Stripe-Signature header and applies the event to the LLC's Stripe account.
// It only ever adds transactions: existing rows are never modified or deleted.
func HandleStripeWebhook(ctx context.Context, payload []byte, signature string) (models.StripeReport, error) {
	client := services.From(ctx).Stripe
	if err := client.VerifySignature(payload, signature, time.Now()); err != nil {
		return models.StripeReport{}, err
	}

	var event stripe.Event
	if err := json.Unmarshal(payload, &event); err != nil {
		return models.StripeReport{}, fmt.Errorf("Invalid Stripe event JSON: %w", err)
	}

	report := models.StripeReport{EventType: event.Type, Skipped: []string{}}
	if !isHandledStripeEvent(event.Type) {
		return report, nil
	}

	stripeSyncing.Lock()
	defer stripeSyncing.Unlock()

	organizations, err := model.Query[models.Organization]().WhereEq("type", models.LLC).Get(ctx)
	if err != nil {
		return report, err
	}

	var matchedOrg *models.Organization
	var stripeAccount models.Account
	var allAccounts []models.Account
	for i := range organizations {
		accounts, err := model.Related[models.Account](&organizations[i], "accounts").Get(ctx)
		if err != nil {
			return report, err
		}
		for _, account := range accounts {
			if account.IsActive && account.Provider != nil && *account.Provider == models.Stripe {
				matchedOrg = &organizations[i]
				stripeAccount = account
				allAccounts = accounts
				break
			}
		}
		if matchedOrg != nil {
			break
		}
	}
	if matchedOrg == nil {
		report.Skipped = append(report.Skipped, "No active LLC account has Stripe as its provider.")
		return report, nil
	}

	handleErr := handleStripeEvent(ctx, client, matchedOrg, stripeAccount, allAccounts, event, &report)
	if handleErr != nil {
		report.Error = handleErr.Error()
	}

	encoded, err := json.Marshal(report)
	if err != nil {
		return report, errors.Join(handleErr, err)
	}
	if err := model.Create(ctx, &models.StripeSync{
		OrganizationID: matchedOrg.ID,
		EventID:        event.ID,
		EventType:      event.Type,
		Report:         string(encoded),
		Failed:         handleErr != nil,
	}); err != nil {
		return report, errors.Join(handleErr, err)
	}

	return report, handleErr
}

func isHandledStripeEvent(eventType string) bool {
	switch eventType {
	case "charge.succeeded", "payout.paid", "refund.created":
		return true
	default:
		return false
	}
}

func handleStripeEvent(
	ctx context.Context,
	client *stripe.Client,
	organization *models.Organization,
	account models.Account,
	allAccounts []models.Account,
	event stripe.Event,
	report *models.StripeReport,
) error {
	switch event.Type {
	case "charge.succeeded":
		return handleStripeCharge(ctx, client, organization, account, event, report)
	case "payout.paid":
		return handleStripePayout(ctx, client, organization, account, allAccounts, event, report)
	case "refund.created":
		return handleStripeRefund(ctx, client, organization, account, event, report)
	default:
		return nil
	}
}

func handleStripeCharge(
	ctx context.Context,
	client *stripe.Client,
	organization *models.Organization,
	account models.Account,
	event stripe.Event,
	report *models.StripeReport,
) error {
	var charge stripe.Charge
	if err := json.Unmarshal(event.Data.Object, &charge); err != nil {
		return fmt.Errorf("Could not read Stripe charge: %w", err)
	}
	if charge.ID == "" || charge.Amount <= 0 {
		return nil
	}

	// Fast-path idempotency and locked-month checks before making any outbound Stripe API calls.
	earlyIDs := []string{charge.ID}
	if charge.BalanceTransaction.ID != "" {
		earlyIDs = append([]string{charge.BalanceTransaction.ID}, earlyIDs...)
	}
	already, err := stripeAlreadyImported(ctx, organization, account.ID, earlyIDs)
	if err != nil || already {
		return err
	}

	day := unixUTCDate(charge.Created, event.Created)
	locked, err := isMonthLocked(ctx, organization, day)
	if err != nil {
		return err
	}
	if locked {
		report.Skipped = append(report.Skipped, fmt.Sprintf("%s, %s, +%s: its month is locked.", day.Format("Jan 2"), charge.ID, amountIn(account.Currency, charge.Amount)))
		return nil
	}

	// Resolve balance transaction to get exact settlement currency, gross amount, and Stripe fee.
	var bt *stripe.BalanceTransaction
	if charge.BalanceTransaction.Object != nil {
		bt = charge.BalanceTransaction.Object
	} else if charge.BalanceTransaction.ID != "" && client.HasAPIKey() {
		fetched, err := client.BalanceTransaction(ctx, charge.BalanceTransaction.ID)
		if err != nil {
			return err
		}
		bt = &fetched
	} else if charge.BalanceTransaction.ID == "" && client.HasAPIKey() {
		fetchedCharge, err := client.Charge(ctx, charge.ID)
		if err != nil {
			return err
		}
		if fetchedCharge.BalanceTransaction.Object != nil {
			bt = fetchedCharge.BalanceTransaction.Object
		} else if fetchedCharge.BalanceTransaction.ID != "" {
			fetched, err := client.BalanceTransaction(ctx, fetchedCharge.BalanceTransaction.ID)
			if err != nil {
				return err
			}
			bt = &fetched
		}
	}

	externalIDs := []string{charge.ID}
	primaryRef := charge.ID
	gross := charge.Amount
	fee := int64(0)
	currency := strings.ToUpper(charge.Currency)
	if bt != nil {
		if bt.ID != "" {
			primaryRef = bt.ID
			externalIDs = append([]string{bt.ID}, externalIDs...)
		}
		if bt.Amount > 0 {
			gross = bt.Amount
		}
		if bt.Fee > 0 {
			fee = bt.Fee
		}
		if bt.Currency != "" {
			currency = strings.ToUpper(bt.Currency)
		}
	}

	if currency != "" && currency != account.Currency {
		report.Skipped = append(report.Skipped, fmt.Sprintf("%s: currency %s does not match Stripe account (%s).", primaryRef, currency, account.Currency))
		return nil
	}

	already, err = stripeAlreadyImported(ctx, organization, account.ID, externalIDs)
	if err != nil || already {
		return err
	}

	history, err := model.Related[models.Transaction](organization, "transactions").
		With("client").
		OrderByDesc("date").OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return err
	}

	if noteHasAnyID(history, account.ID, externalIDs) {
		return rememberStripeIDs(ctx, organization, account, event.Type, externalIDs)
	}

	usdRate, madRate, ok := accountRates(account, history)
	if !ok {
		report.Skipped = append(report.Skipped, fmt.Sprintf("%s: add it by hand, as no %s rate is known yet.", primaryRef, account.Currency))
		return nil
	}

	customerName := strings.TrimSpace(charge.BillingDetails.Name)
	customerEmail := strings.TrimSpace(charge.BillingDetails.Email)
	if customerName == "" && customerEmail == "" && charge.Customer != "" && client.HasAPIKey() {
		if cust, err := client.Customer(ctx, charge.Customer); err == nil {
			customerName = strings.TrimSpace(cust.Name)
			customerEmail = strings.TrimSpace(cust.Email)
		}
	}

	displayName := customerName
	if displayName == "" {
		displayName = customerEmail
	}
	if displayName == "" {
		displayName = strings.TrimSpace(charge.Description)
	}
	if displayName == "" {
		displayName = "Stripe customer"
	}

	description := strings.TrimSpace(charge.Description)
	if description == "" {
		description = displayName
	}

	note := "Stripe " + primaryRef
	if primaryRef != charge.ID {
		note = fmt.Sprintf("Stripe %s · %s", charge.ID, primaryRef)
	}

	main := models.Transaction{
		Type:         models.MoneyIn,
		Date:         day,
		AccountID:    &account.ID,
		Currency:     account.Currency,
		Amount:       gross,
		USDRate:      usdRate,
		MADRate:      madRate,
		Counterparty: new(truncate(displayName, 255)),
		Description:  new(truncate(description, 255)),
		Note:         new(truncate(note, 255)),
	}

	// Match against saved clients first (name or email), then past transactions (Wise rules), else draft.
	clients, err := model.Query[models.Client]().WhereEq("user_id", organization.UserID).Get(ctx)
	if err != nil {
		return err
	}
	if matched := matchStripeClient(clients, customerName, customerEmail); matched != nil {
		main.ClientID = &matched.ID
		main.Counterparty = nil
		main.Category = new(models.ClientRevenue)
	} else {
		books := wiseBooks{organization: organization, account: account, history: history}
		books.categorize(&main, displayName)
	}

	transactions := []models.Transaction{main}
	if fee > 0 {
		feeNote := "Processing fee · " + note
		feeRow := models.Transaction{
			Type:         models.MoneyOut,
			Date:         day,
			AccountID:    &account.ID,
			Currency:     account.Currency,
			Amount:       fee,
			USDRate:      usdRate,
			MADRate:      madRate,
			Category:     new(models.BankFees),
			Counterparty: new("Stripe"),
			Description:  new("Processing fee"),
			Note:         new(truncate(feeNote, 255)),
		}
		transactions = append(transactions, feeRow)
	}

	return saveStripeTransactions(ctx, organization, account, event.Type, externalIDs, transactions, report)
}

func handleStripePayout(
	ctx context.Context,
	client *stripe.Client,
	organization *models.Organization,
	account models.Account,
	allAccounts []models.Account,
	event stripe.Event,
	report *models.StripeReport,
) error {
	var payout stripe.Payout
	if err := json.Unmarshal(event.Data.Object, &payout); err != nil {
		return fmt.Errorf("Could not read Stripe payout: %w", err)
	}
	if payout.ID == "" || payout.Amount <= 0 {
		return nil
	}

	currency := strings.ToUpper(payout.Currency)
	if currency != "" && currency != account.Currency {
		report.Skipped = append(report.Skipped, fmt.Sprintf("%s: currency %s does not match Stripe account (%s).", payout.ID, currency, account.Currency))
		return nil
	}

	externalIDs := []string{payout.ID}
	already, err := stripeAlreadyImported(ctx, organization, account.ID, externalIDs)
	if err != nil || already {
		return err
	}

	dest, ok := payoutDestinationAccount(allAccounts, account)
	if !ok {
		report.Skipped = append(report.Skipped, fmt.Sprintf("%s: no active %s bank account found for payout destination.", payout.ID, account.Currency))
		return nil
	}

	history, err := model.Related[models.Transaction](organization, "transactions").
		With("client").
		OrderByDesc("date").OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return err
	}

	if noteHasAnyID(history, account.ID, externalIDs) {
		return rememberStripeIDs(ctx, organization, account, event.Type, externalIDs)
	}

	day := unixUTCDate(payout.ArrivalDate, payout.Created)
	if day.IsZero() {
		day = unixUTCDate(event.Created, 0)
	}

	// Avoid duplicating a payout transfer that was already entered manually.
	for _, past := range history {
		if past.Type == models.Transfer &&
			past.AccountID != nil && *past.AccountID == account.ID &&
			past.ToAccountID != nil && *past.ToAccountID == dest.ID &&
			past.Amount == payout.Amount &&
			daysApart(past.Date, day) <= stripePayoutMatchDays {
			report.Skipped = append(report.Skipped, fmt.Sprintf("%s, %s, -%s: a transfer of the same amount is there already.", day.Format("Jan 2"), payout.ID, amountIn(account.Currency, payout.Amount)))
			return rememberStripeIDs(ctx, organization, account, event.Type, externalIDs)
		}
	}

	locked, err := isMonthLocked(ctx, organization, day)
	if err != nil {
		return err
	}
	if locked {
		report.Skipped = append(report.Skipped, fmt.Sprintf("%s, %s, -%s: its month is locked.", day.Format("Jan 2"), payout.ID, amountIn(account.Currency, payout.Amount)))
		return nil
	}

	usdRate, madRate, ok := accountRates(account, history)
	if !ok {
		report.Skipped = append(report.Skipped, fmt.Sprintf("%s: add it by hand, as no %s rate is known yet.", payout.ID, account.Currency))
		return nil
	}

	destLabel := dest.Name
	if dest.Provider != nil && *dest.Provider == models.Wise {
		destLabel = "Wise"
	}
	note := "Stripe " + payout.ID
	toAmount := payout.Amount

	transfer := models.Transaction{
		Type:        models.Transfer,
		Date:        day,
		AccountID:   &account.ID,
		ToAccountID: &dest.ID,
		Currency:    account.Currency,
		Amount:      payout.Amount,
		ToAmount:    &toAmount,
		USDRate:     usdRate,
		MADRate:     madRate,
		Description: new(truncate("Stripe payout to "+destLabel, 255)),
		Note:        new(truncate(note, 255)),
	}

	transactions := []models.Transaction{transfer}

	// Instant payouts can carry a fee on the payout's balance transaction.
	var payoutFee int64
	if payout.BalanceTransaction.Object != nil {
		payoutFee = payout.BalanceTransaction.Object.Fee
	} else if payout.BalanceTransaction.ID != "" && client.HasAPIKey() {
		if bt, err := client.BalanceTransaction(ctx, payout.BalanceTransaction.ID); err == nil {
			payoutFee = bt.Fee
		}
	}
	if payoutFee > 0 {
		feeRow := models.Transaction{
			Type:         models.MoneyOut,
			Date:         day,
			AccountID:    &account.ID,
			Currency:     account.Currency,
			Amount:       payoutFee,
			USDRate:      usdRate,
			MADRate:      madRate,
			Category:     new(models.BankFees),
			Counterparty: new("Stripe"),
			Description:  new("Payout fee"),
			Note:         new(truncate("Payout fee · "+note, 255)),
		}
		transactions = append(transactions, feeRow)
	}

	return saveStripeTransactions(ctx, organization, account, event.Type, externalIDs, transactions, report)
}

func handleStripeRefund(
	ctx context.Context,
	client *stripe.Client,
	organization *models.Organization,
	account models.Account,
	event stripe.Event,
	report *models.StripeReport,
) error {
	var refund stripe.Refund
	if err := json.Unmarshal(event.Data.Object, &refund); err != nil {
		return fmt.Errorf("Could not read Stripe refund: %w", err)
	}
	if refund.ID == "" || refund.Amount <= 0 {
		return nil
	}
	if refund.Status != "" && refund.Status != "succeeded" {
		return nil
	}

	var bt *stripe.BalanceTransaction
	if refund.BalanceTransaction.Object != nil {
		bt = refund.BalanceTransaction.Object
	} else if refund.BalanceTransaction.ID != "" && client.HasAPIKey() {
		fetched, err := client.BalanceTransaction(ctx, refund.BalanceTransaction.ID)
		if err != nil {
			return err
		}
		bt = &fetched
	}

	externalIDs := []string{refund.ID}
	amount := refund.Amount
	currency := strings.ToUpper(refund.Currency)
	if bt != nil {
		if bt.ID != "" {
			externalIDs = append([]string{bt.ID}, externalIDs...)
		}
		if bt.Amount != 0 {
			if bt.Amount < 0 {
				amount = -bt.Amount
			} else {
				amount = bt.Amount
			}
		}
		if bt.Currency != "" {
			currency = strings.ToUpper(bt.Currency)
		}
	}

	if currency != "" && currency != account.Currency {
		report.Skipped = append(report.Skipped, fmt.Sprintf("%s: currency %s does not match Stripe account (%s).", refund.ID, currency, account.Currency))
		return nil
	}

	already, err := stripeAlreadyImported(ctx, organization, account.ID, externalIDs)
	if err != nil || already {
		return err
	}

	history, err := model.Related[models.Transaction](organization, "transactions").
		With("client").
		OrderByDesc("date").OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return err
	}

	if noteHasAnyID(history, account.ID, externalIDs) {
		return rememberStripeIDs(ctx, organization, account, event.Type, externalIDs)
	}

	day := unixUTCDate(refund.Created, event.Created)
	locked, err := isMonthLocked(ctx, organization, day)
	if err != nil {
		return err
	}
	if locked {
		report.Skipped = append(report.Skipped, fmt.Sprintf("%s, %s, -%s: its month is locked.", day.Format("Jan 2"), refund.ID, amountIn(account.Currency, amount)))
		return nil
	}

	usdRate, madRate, ok := accountRates(account, history)
	if !ok {
		report.Skipped = append(report.Skipped, fmt.Sprintf("%s: add it by hand, as no %s rate is known yet.", refund.ID, account.Currency))
		return nil
	}

	description := "Stripe refund"
	if refund.Reason != "" {
		description = "Stripe refund (" + strings.ReplaceAll(refund.Reason, "_", " ") + ")"
	}
	note := "Stripe " + refund.ID
	if refund.Charge != "" {
		note = fmt.Sprintf("Stripe %s · %s", refund.ID, refund.Charge)
	}

	row := models.Transaction{
		Type:         models.MoneyOut,
		Date:         day,
		AccountID:    &account.ID,
		Currency:     account.Currency,
		Amount:       amount,
		USDRate:      usdRate,
		MADRate:      madRate,
		Counterparty: new("Stripe refund"),
		Description:  new(truncate(description, 255)),
		Note:         new(truncate(note, 255)),
		IsDraft:      true,
	}

	return saveStripeTransactions(ctx, organization, account, event.Type, externalIDs, []models.Transaction{row}, report)
}

func saveStripeTransactions(
	ctx context.Context,
	organization *models.Organization,
	account models.Account,
	eventType string,
	externalIDs []string,
	transactions []models.Transaction,
	report *models.StripeReport,
) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := rememberStripeIDs(ctx, organization, account, eventType, externalIDs); err != nil {
			return err
		}
		for i := range transactions {
			if err := model.CreateRelated(ctx, organization, &transactions[i], "transactions"); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	for _, transaction := range transactions {
		report.Added++
		if transaction.IsDraft {
			report.Drafts++
		}
	}

	return nil
}

func stripeAlreadyImported(ctx context.Context, organization *models.Organization, accountID int64, externalIDs []string) (bool, error) {
	for _, id := range externalIDs {
		if id == "" {
			continue
		}
		exists, err := model.Related[models.StripeImport](organization, "stripe_imports").
			WhereEq("account_id", accountID).
			WhereEq("external_id", id).
			Exists(ctx)
		if err != nil || exists {
			return exists, err
		}
	}

	return false, nil
}

func rememberStripeIDs(ctx context.Context, organization *models.Organization, account models.Account, eventType string, externalIDs []string) error {
	seen := map[string]bool{}
	for _, id := range externalIDs {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		exists, err := model.Related[models.StripeImport](organization, "stripe_imports").
			WhereEq("account_id", account.ID).
			WhereEq("external_id", id).
			Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		if err := model.Create(ctx, &models.StripeImport{
			OrganizationID: organization.ID,
			AccountID:      account.ID,
			ExternalID:     id,
			EventType:      eventType,
		}); err != nil {
			return err
		}
	}

	return nil
}

func noteHasAnyID(history []models.Transaction, accountID int64, ids []string) bool {
	for _, transaction := range history {
		if transaction.Note == nil || transaction.ChangeTo(accountID) == 0 {
			continue
		}
		for _, id := range ids {
			if id != "" && strings.Contains(*transaction.Note, id) {
				return true
			}
		}
	}

	return false
}

func matchStripeClient(clients []models.Client, name, email string) *models.Client {
	wantedName := normalizeName(name)
	wantedEmail := strings.ToLower(strings.TrimSpace(email))

	if wantedEmail != "" {
		for i := range clients {
			if clients[i].Email != nil && strings.ToLower(strings.TrimSpace(*clients[i].Email)) == wantedEmail {
				return &clients[i]
			}
		}
	}
	if wantedName != "" {
		for i := range clients {
			if normalizeName(clients[i].Name) == wantedName {
				return &clients[i]
			}
		}
	}

	return nil
}

func payoutDestinationAccount(accounts []models.Account, stripeAccount models.Account) (models.Account, bool) {
	for _, a := range accounts {
		if a.ID != stripeAccount.ID && a.IsActive && a.Currency == stripeAccount.Currency && a.Provider != nil && *a.Provider == models.Wise {
			return a, true
		}
	}
	for _, a := range accounts {
		if a.ID != stripeAccount.ID && a.IsActive && a.Currency == stripeAccount.Currency && a.Type == models.BankAccount {
			return a, true
		}
	}

	return models.Account{}, false
}

func isMonthLocked(ctx context.Context, organization *models.Organization, day date.Date) (bool, error) {
	return model.Related[models.LockedMonth](organization, "locked_months").
		WhereEq("year", day.Year).WhereEq("month", int(day.Month)).
		Exists(ctx)
}

func accountRates(account models.Account, history []models.Transaction) (usdRate, madRate float64, ok bool) {
	madRate = wiseDefaultMADRate
	if len(history) > 0 {
		madRate = history[0].MADRate
	}

	switch account.Currency {
	case "USD":
		return 1, madRate, true
	case "MAD":
		return 1 / madRate, madRate, true
	default:
		index := slices.IndexFunc(history, func(t models.Transaction) bool { return t.Currency == account.Currency })
		if index < 0 {
			return 0, madRate, false
		}
		return history[index].USDRate, madRate, true
	}
}

func unixUTCDate(primary, fallback int64) date.Date {
	ts := primary
	if ts <= 0 {
		ts = fallback
	}
	if ts <= 0 {
		return date.Date{}
	}
	t := time.Unix(ts, 0).UTC()
	return date.Date{Year: t.Year(), Month: t.Month(), Day: t.Day()}
}
