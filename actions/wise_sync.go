package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/wise"
)

const (
	// WiseSyncEvery is how often the statements are read by themselves, and WiseRetryAfter how soon after a failure.
	WiseSyncEvery  = 72 * time.Hour
	WiseRetryAfter = 6 * time.Hour
	// WiseCheckInterval is how often the server looks if a sync is due.
	WiseCheckInterval = time.Hour

	// A sync reads the last 30 days, or back to a week before the last one that worked, if that's earlier.
	wiseLookbackDays = 30
	wiseOverlapDays  = 7
	// Wise gives at most 469 days at once.
	wiseMaxDays = 460
	// A transaction that was written by hand may be a couple of days away from the day that Wise says.
	wiseMatchDays = 2
	// A Stripe payout transfer recorded via webhook may arrive in Wise a few business days apart.
	wiseStripeMatchDays = 7
	// The dirham rate for books that don't have a transaction yet.
	wiseDefaultMADRate = 9.928
)

// Only one sync runs at a time, so that the button and the schedule don't add the same movement.
var wiseSyncing sync.Mutex

// SyncWiseWhenDue reads the statements of Wise for every LLC that has a Wise account, once every three days.
func SyncWiseWhenDue(ctx context.Context) error {
	if !services.From(ctx).Wise.IsConnected() {
		return nil
	}

	organizations, err := model.Query[models.Organization]().WhereEq("type", models.LLC).Get(ctx)
	if err != nil {
		return err
	}

	var failures []error
	for _, organization := range organizations {
		accounts, err := wiseAccounts(ctx, &organization)
		if err != nil {
			return err
		}
		if len(accounts) == 0 {
			continue
		}

		last, err := model.Related[models.WiseSync](&organization, "wise_syncs").OrderByDesc("id").Limit(1).Get(ctx)
		if err != nil {
			return err
		}
		if len(last) > 0 {
			wait := WiseSyncEvery
			if last[0].Failed {
				wait = WiseRetryAfter
			}
			if time.Since(last[0].CreatedAt) < wait {
				continue
			}
		}

		if _, err := SyncWise(ctx, organization); err != nil {
			failures = append(failures, err)
		}
	}

	return errors.Join(failures...)
}

// SyncWise adds to the books the movements of the Wise balances that aren't in them yet. It only ever adds
// transactions: the ones that are there are never changed or deleted. What it did is kept, a failure included.
func SyncWise(ctx context.Context, organization models.Organization) (models.WiseReport, error) {
	wiseSyncing.Lock()
	defer wiseSyncing.Unlock()

	report := models.WiseReport{Skipped: []string{}, Balances: []models.WiseBalance{}}
	syncErr := syncWise(ctx, &organization, &report)
	if syncErr != nil {
		report.Error = syncErr.Error()
	}

	encoded, err := json.Marshal(report)
	if err != nil {
		return report, err
	}
	if err := model.Create(ctx, &models.WiseSync{OrganizationID: organization.ID, Report: string(encoded), Failed: syncErr != nil}); err != nil {
		return report, errors.Join(syncErr, err)
	}

	return report, syncErr
}

func wiseAccounts(ctx context.Context, organization *models.Organization) ([]models.Account, error) {
	accounts, err := model.Related[models.Account](organization, "accounts").Get(ctx)

	return slices.DeleteFunc(accounts, func(a models.Account) bool {
		return a.Provider == nil || *a.Provider != models.Wise
	}), err
}

func syncWise(ctx context.Context, organization *models.Organization, report *models.WiseReport) error {
	client := services.From(ctx).Wise
	if !client.IsConnected() {
		return errors.New("Wise isn't connected. Set WISE_API_TOKEN.")
	}

	accounts, err := wiseAccounts(ctx, organization)
	if err != nil {
		return err
	}
	if len(accounts) == 0 {
		return errors.New("No account of the company has Wise as its provider. Set it in LLC settings.")
	}

	profileID, err := client.ProfileID(ctx)
	if err != nil {
		return err
	}
	balances, err := client.Balances(ctx, profileID)
	if err != nil {
		return err
	}

	from, err := wiseSyncStart(ctx, organization)
	if err != nil {
		return err
	}

	for _, account := range accounts {
		if slices.ContainsFunc(accounts, func(other models.Account) bool {
			return other.ID != account.ID && other.Currency == account.Currency
		}) {
			return fmt.Errorf("Two Wise accounts are in %s. Keep Wise as the provider of one of them only.", account.Currency)
		}

		index := slices.IndexFunc(balances, func(b wise.Balance) bool { return b.Currency == account.Currency })
		if index < 0 {
			report.Skipped = append(report.Skipped, account.Name+": Wise has no "+account.Currency+" balance.")

			continue
		}

		// A few days more than what's added, so that older transactions are matched with their own movements...
		start := time.Date(from.Year, from.Month, from.Day, 0, 0, 0, 0, time.UTC)
		statement, err := client.Statement(ctx, profileID, balances[index], start.AddDate(0, 0, -wiseMatchDays-1), time.Now())
		if err != nil {
			return err
		}

		if err := importWiseStatement(ctx, organization, account, statement, from, report); err != nil {
			return err
		}
	}

	return nil
}

func wiseSyncStart(ctx context.Context, organization *models.Organization) (date.Date, error) {
	today := date.Today(ctx)
	from := today.AddDays(-wiseLookbackDays)

	worked, err := model.Related[models.WiseSync](organization, "wise_syncs").
		WhereEq("failed", false).OrderByDesc("id").Limit(1).Get(ctx)
	if err != nil {
		return from, err
	}
	if len(worked) > 0 {
		last := worked[0].CreatedAt.UTC()
		since := date.Date{Year: last.Year(), Month: last.Month(), Day: last.Day()}.AddDays(-wiseOverlapDays)
		if from.After(since) {
			from = since
		}
	}

	if oldest := today.AddDays(-wiseMaxDays); oldest.After(from) {
		from = oldest
	}
	if floor := services.From(ctx).WiseSyncFrom; floor != "" {
		day, err := date.Parse(floor)
		if err != nil {
			return from, errors.New("Write WISE_SYNC_FROM like 2026-12-01.")
		}
		if day.After(from) {
			from = day
		}
	}

	return from, nil
}

// wiseMovement is what a reference of Wise did to a balance in one direction.
type wiseMovement struct {
	reference string
	key       string
	direction models.TransactionType
	day       date.Date
	// total is what the balance changed by and fee the part of it that Wise kept, in cents and above zero.
	total, fee int64
	line       wise.Line
}

// change is what it added to the balance.
func (m wiseMovement) change() int64 {
	if m.direction == models.MoneyIn {
		return m.total
	}

	return -m.total
}

// main is the amount of the transaction that's next to the one of the fee. For money that came in, it's what was
// paid, and for money that left, what reached the other side.
func (m wiseMovement) main() int64 {
	if m.direction == models.MoneyIn {
		return m.total + m.fee
	}

	return m.total - m.fee
}

func (m wiseMovement) isTopUp() bool {
	return m.direction == models.MoneyIn && m.line.Details.Type == "MONEY_ADDED"
}

func (m wiseMovement) name() string {
	details := m.line.Details
	switch {
	case details.Merchant != nil && details.Merchant.Name != "":
		return strings.TrimSpace(details.Merchant.Name)
	case m.direction == models.MoneyIn:
		return strings.TrimSpace(details.SenderName)
	case details.Recipient != nil:
		return strings.TrimSpace(details.Recipient.Name)
	default:
		return ""
	}
}

var wiseReference = regexp.MustCompile(`([A-Z][A-Z_]*[A-Z])-([0-9][0-9a-fA-F-]*)`)

// wiseKey is the same for the references that the statements and the exports of Wise write differently.
func wiseKey(reference string) string {
	return strings.Replace(reference, "CARD_TRANSACTION-", "CARD-", 1)
}

func wiseKeys(note *string) []string {
	if note == nil {
		return nil
	}

	var keys []string
	for _, reference := range wiseReference.FindAllString(*note, -1) {
		keys = append(keys, wiseKey(reference))
	}

	return keys
}

func wiseMovements(statement wise.Statement, currency string) []*wiseMovement {
	var movements []*wiseMovement
	found := map[string]*wiseMovement{}

	for _, line := range statement.Transactions {
		total := cents(line.Amount.Value)
		if total == 0 || line.Reference == "" || (line.Amount.Currency != "" && line.Amount.Currency != currency) {
			continue
		}

		direction := models.MoneyOut
		if line.Type == "CREDIT" {
			direction = models.MoneyIn
		}

		var fee int64
		if line.TotalFees.Currency == "" || line.TotalFees.Currency == currency {
			fee = cents(line.TotalFees.Value)
		}

		key := wiseKey(line.Reference)
		movement, ok := found[key+string(direction)]
		if !ok {
			reference := line.Reference
			if number, isCard := strings.CutPrefix(reference, "CARD-"); isCard {
				reference = "CARD_TRANSACTION-" + number
			}
			day := line.Date.UTC()
			movement = &wiseMovement{
				reference: reference,
				key:       key,
				direction: direction,
				day:       date.Date{Year: day.Year(), Month: day.Month(), Day: day.Day()},
				line:      line,
			}
			found[key+string(direction)] = movement
			movements = append(movements, movement)
		}
		movement.total += total
		movement.fee += fee
	}

	for _, movement := range movements {
		// A line that's only a fee stays one transaction...
		if movement.direction == models.MoneyOut && movement.fee >= movement.total {
			movement.fee = 0
		}
	}

	sort.SliceStable(movements, func(i, j int) bool { return movements[j].day.After(movements[i].day) })

	return movements
}

func cents(value float64) int64 {
	return int64(math.Round(math.Abs(value) * 100))
}

func importWiseStatement(ctx context.Context, organization *models.Organization, account models.Account, statement wise.Statement, from date.Date, report *models.WiseReport) error {
	history, err := model.Related[models.Transaction](organization, "transactions").
		With("client").
		OrderByDesc("date").OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return err
	}

	imports, err := model.Related[models.WiseImport](organization, "wise_imports").WhereEq("account_id", account.ID).Get(ctx)
	if err != nil {
		return err
	}
	imported := map[string]bool{}
	for _, entry := range imports {
		imported[entry.Reference+entry.Direction] = true
	}

	movements := wiseMovements(statement, account.Currency)
	claimed := map[int64]bool{}
	known := map[*wiseMovement]bool{}

	// First the transactions that say which movement they are...
	for _, movement := range movements {
		var same []models.Transaction
		sameWay := false
		for _, transaction := range history {
			change := transaction.ChangeTo(account.ID)
			if change != 0 && slices.Contains(wiseKeys(transaction.Note), movement.key) {
				same = append(same, transaction)
				sameWay = sameWay || (change > 0) == (movement.direction == models.MoneyIn)
			}
		}

		if !sameWay && !imported[movement.key+string(movement.direction)] {
			// Also recognize a Stripe payout transfer already recorded via Stripe webhook so Wise sync never double-counts it.
			if matchWiseStripePayout(history, account, movement, claimed) {
				known[movement] = true
			}
			continue
		}
		known[movement] = true
		for _, transaction := range same {
			claimed[transaction.ID] = true
		}
	}

	// ...then the ones that were written without it, which are left as they are.
	var added []*wiseMovement
	for _, movement := range movements {
		switch {
		case known[movement]:
			if !imported[movement.key+string(movement.direction)] {
				if err := rememberWise(ctx, organization, account, movement); err != nil {
					return err
				}
			}
		case matchWise(history, account, movement, claimed):
			if !from.After(movement.day) {
				report.Skipped = append(report.Skipped, describeWise(account, movement)+": a transaction of the same amount is there already.")
			}
		case !from.After(movement.day):
			added = append(added, movement)
		}
	}

	books := wiseBooks{organization: organization, account: account, history: history}
	for _, movement := range added {
		locked, err := model.Related[models.LockedMonth](organization, "locked_months").
			WhereEq("year", movement.day.Year).WhereEq("month", int(movement.day.Month)).
			Exists(ctx)
		if err != nil {
			return err
		}
		if locked {
			report.Skipped = append(report.Skipped, describeWise(account, movement)+": its month is locked.")

			continue
		}

		transactions, ok := books.transactions(movement)
		if !ok {
			report.Skipped = append(report.Skipped, describeWise(account, movement)+": add it by hand, as no "+account.Currency+" rate is known yet.")

			continue
		}

		err = db.Transaction(ctx, func(ctx context.Context) error {
			if err := rememberWise(ctx, organization, account, movement); err != nil {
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
	}

	if statement.EndBalance != nil {
		all, err := model.Related[models.Transaction](organization, "transactions").Get(ctx)
		if err != nil {
			return err
		}

		balance := account.OpeningBalance
		for _, transaction := range all {
			balance += transaction.ChangeTo(account.ID)
		}

		report.Balances = append(report.Balances, models.WiseBalance{
			Account:  account.Name,
			Currency: account.Currency,
			Wise:     int64(math.Round(statement.EndBalance.Value * 100)),
			Floki:    balance,
		})
	}

	return nil
}

func rememberWise(ctx context.Context, organization *models.Organization, account models.Account, movement *wiseMovement) error {
	return model.Create(ctx, &models.WiseImport{
		OrganizationID: organization.ID,
		AccountID:      account.ID,
		Reference:      movement.key,
		Direction:      string(movement.direction),
	})
}

// matchWiseStripePayout links an incoming "STRIPE" Wise movement to an existing Stripe->Wise payout transfer
// of the same amount within wiseStripeMatchDays so Wise sync never double-counts Stripe payouts.
func matchWiseStripePayout(history []models.Transaction, account models.Account, movement *wiseMovement, claimed map[int64]bool) bool {
	if movement.direction != models.MoneyIn {
		return false
	}
	if !strings.Contains(normalizeName(movement.name()), "stripe") &&
		!strings.Contains(normalizeName(movement.line.Details.Description), "stripe") {
		return false
	}

	best, bestDays := int64(0), math.MaxInt
	for _, transaction := range history {
		if claimed[transaction.ID] || transaction.Type != models.Transfer {
			continue
		}
		if transaction.ToAccountID == nil || *transaction.ToAccountID != account.ID {
			continue
		}
		if transaction.ChangeTo(account.ID) != movement.change() {
			continue
		}
		days := daysApart(transaction.Date, movement.day)
		if days > wiseStripeMatchDays {
			continue
		}
		if days < bestDays {
			best, bestDays = transaction.ID, days
		}
	}
	if best == 0 {
		return false
	}
	claimed[best] = true

	return true
}

// matchWise claims the transaction, or the one with its fee, that has the amount of the movement around its day.
func matchWise(history []models.Transaction, account models.Account, movement *wiseMovement, claimed map[int64]bool) bool {
	sign := int64(1)
	if movement.direction == models.MoneyOut {
		sign = -1
	}

	find := func(changes ...int64) bool {
		best, bestScore := int64(0), math.MaxInt
		for _, transaction := range history {
			if claimed[transaction.ID] || !slices.Contains(changes, transaction.ChangeTo(account.ID)) {
				continue
			}

			days := daysApart(transaction.Date, movement.day)
			if days > wiseMatchDays {
				continue
			}
			score := days * 2
			if normalizeName(transaction.Name()) != normalizeName(movement.name()) {
				score++
			}
			if score < bestScore {
				best, bestScore = transaction.ID, score
			}
		}
		if best != 0 {
			claimed[best] = true
		}

		return best != 0
	}

	if !find(movement.change(), sign*movement.main()) {
		return false
	}

	// The fee may be a transaction of its own, which goes with it.
	if movement.fee > 0 {
		find(-movement.fee)
	}

	return true
}

func daysApart(a, b date.Date) int {
	day := func(d date.Date) time.Time { return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC) }

	return int(math.Abs(day(a).Sub(day(b)).Hours() / 24))
}

func normalizeName(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}

		return -1
	}, name)
}

func describeWise(account models.Account, movement *wiseMovement) string {
	name := movement.name()
	if name == "" {
		name = movement.reference
	}
	sign := "-"
	if movement.direction == models.MoneyIn {
		sign = "+"
	}

	return fmt.Sprintf("%s, %s, %s%s", movement.day.Format("Jan 2"), name, sign, amountIn(account.Currency, movement.total))
}

func amountIn(currency string, amount int64) string {
	value := fmt.Sprintf("%d.%02d", amount/100, amount%100)
	if currency == "USD" {
		return "$" + value
	}

	return value + " " + currency
}

// wiseBooks writes movements the way that the books already do.
type wiseBooks struct {
	organization *models.Organization
	account      models.Account
	// history starts with the latest transactions.
	history []models.Transaction
}

func (b wiseBooks) transactions(movement *wiseMovement) ([]models.Transaction, bool) {
	madRate := wiseDefaultMADRate
	if len(b.history) > 0 {
		madRate = b.history[0].MADRate
	}

	usdRate := 0.0
	switch b.account.Currency {
	case "USD":
		usdRate = 1
	case "MAD":
		usdRate = 1 / madRate
	default:
		index := slices.IndexFunc(b.history, func(t models.Transaction) bool { return t.Currency == b.account.Currency })
		if index < 0 {
			return nil, false
		}
		usdRate = b.history[index].USDRate
	}

	row := func(kind models.TransactionType, amount int64, name, description, note string) models.Transaction {
		transaction := models.Transaction{
			Type:      kind,
			Date:      movement.day,
			AccountID: &b.account.ID,
			Currency:  b.account.Currency,
			Amount:    amount,
			USDRate:   usdRate,
			MADRate:   madRate,
			Note:      &note,
		}
		if name != "" {
			transaction.Counterparty = new(truncate(name, 255))
		}
		if description != "" {
			transaction.Description = new(truncate(description, 255))
		}

		return transaction
	}

	name := movement.name()
	description := name
	if description == "" {
		description = movement.line.Details.Description
	}

	var main models.Transaction
	feeLabel := "Transfer fee"

	switch owner := b.organization.OwnerName; {
	case movement.isTopUp() || (movement.direction == models.MoneyIn && owner != nil && normalizeName(name) != "" && normalizeName(name) == normalizeName(*owner)):
		feeLabel = "Top-up fee"
		description = "Top-up"
		if movement.fee > 0 {
			currency := b.account.Currency
			description = fmt.Sprintf("Top-up: you paid %s; Wise kept %s and credited %s",
				amountIn(currency, movement.main()), amountIn(currency, movement.fee), amountIn(currency, movement.total))
		}
		main = row(models.MoneyIn, movement.main(), b.ownerName(), description, movement.reference)
		main.Category = new(models.OwnerContribution)
	default:
		if movement.direction == models.MoneyIn {
			feeLabel = "Receiving fee"
		} else if movement.line.Details.Type == "CARD" {
			feeLabel = "Card fee"
		}
		main = row(movement.direction, movement.main(), name, description, movement.reference)
		b.categorize(&main, name)
	}

	transactions := []models.Transaction{main}
	if movement.fee > 0 {
		fee := row(models.MoneyOut, movement.fee, "Wise", feeLabel, feeLabel+" · "+movement.reference)
		fee.Category = new(models.BankFees)
		transactions = append(transactions, fee)
	}

	return transactions, true
}

// categorize gives it the category and the client of the last transaction with the same name going the same way. A
// name that the books don't know makes it a draft, for its category to be chosen.
func (b wiseBooks) categorize(transaction *models.Transaction, name string) {
	wanted := normalizeName(name)
	// The company's own name is on moves between its accounts, which say nothing about what they are.
	if wanted != "" && wanted != normalizeName(text(b.organization.Name)) {
		for _, past := range b.history {
			if past.IsDraft || past.Category == nil || past.Type != transaction.Type || normalizeName(past.Name()) != wanted {
				continue
			}

			category := *past.Category
			transaction.Category = &category
			transaction.ClientID = past.ClientID
			if past.ClientID != nil {
				transaction.Counterparty = nil
			}

			return
		}
	}

	transaction.IsDraft = true
}

// ownerName is how the books name the owner on the money that they put in.
func (b wiseBooks) ownerName() string {
	for _, past := range b.history {
		if past.Category != nil && *past.Category == models.OwnerContribution && past.AccountID != nil && *past.AccountID == b.account.ID && past.Counterparty != nil {
			return *past.Counterparty
		}
	}
	if b.organization.OwnerName != nil {
		return *b.organization.OwnerName
	}

	return ""
}

func text(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func truncate(value string, length int) string {
	if runes := []rune(value); len(runes) > length {
		return string(runes[:length])
	}

	return value
}
