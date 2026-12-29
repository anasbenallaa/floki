package mcpservers

import (
	"context"
	"encoding/json/v2"
	"maps"
	"slices"
	"strings"

	mcp "github.com/reusserdesign/laravel-go-mcp"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/actions"
	"app/handlers/transactions"
	"app/models"
)

const defaultLimit = 50

var transactionTypes = []string{string(models.MoneyIn), string(models.MoneyOut), string(models.Transfer)}

type transaction struct {
	ID   int64                  `json:"id"`
	Type models.TransactionType `json:"type"`
	Date date.Date              `json:"date"`
	// AccountID is null for an expense that the owner paid personally.
	AccountID    *int64           `json:"account_id"`
	ToAccountID  *int64           `json:"to_account_id,omitzero"`
	Amount       float64          `json:"amount"`
	Currency     string           `json:"currency"`
	Fee          float64          `json:"fee"`
	ToAmount     *float64         `json:"to_amount,omitzero"`
	AmountUSD    float64          `json:"amount_usd"`
	USDRate      float64          `json:"usd_rate"`
	MADRate      float64          `json:"mad_rate"`
	Category     *models.Category `json:"category"`
	ClientID     *int64           `json:"client_id,omitzero"`
	Name         string           `json:"name,omitzero"`
	Description  *string          `json:"description,omitzero"`
	Note         *string          `json:"note,omitzero"`
	IsDraft      bool             `json:"is_draft"`
	IsPaidByUser bool             `json:"paid_by_owner"`
}

// describe needs the client to be loaded.
func describe(t models.Transaction) transaction {
	described := transaction{
		ID: t.ID, Type: t.Type, Date: t.Date, AccountID: t.AccountID, ToAccountID: t.ToAccountID,
		Amount: money(t.Amount), Currency: t.Currency, Fee: money(t.Fee), AmountUSD: money(t.AmountUSD()),
		USDRate: t.USDRate, MADRate: t.MADRate, Category: t.Category, ClientID: t.ClientID, Name: t.Name(),
		Description: t.Description, Note: t.Note, IsDraft: t.IsDraft, IsPaidByUser: t.IsPaidByOwner(),
	}
	if t.ToAmount != nil {
		described.ToAmount = new(money(*t.ToAmount))
	}

	return described
}

// llcTransactions are the latest first, with their clients.
func llcTransactions(ctx context.Context) ([]models.Transaction, error) {
	llc, ok, err := organization(ctx, models.LLC)
	if err != nil || !ok {
		return nil, err
	}

	return model.Related[models.Transaction](&llc, "transactions").
		With("client").
		OrderByDesc("date").OrderByDesc("id").
		Get(ctx)
}

type ListTransactions struct{ readOnly }

type listTransactions struct {
	From      *date.Date `json:"from"`
	To        *date.Date `json:"to"`
	Type      string     `json:"type"`
	Category  string     `json:"category"`
	AccountID int64      `json:"account_id"`
	ClientID  int64      `json:"client_id"`
	Drafts    *bool      `json:"drafts"`
	Search    string     `json:"search"`
	Limit     int        `json:"limit"`
	Offset    int        `json:"offset"`
}

func (ListTransactions) Description() string {
	return "Lists the transactions of the LLC, the latest first."
}

func (ListTransactions) Schema() mcp.Schema {
	return object(map[string]any{
		"from":       text("The first day, as YYYY-MM-DD."),
		"to":         text("The last day, as YYYY-MM-DD."),
		"type":       text("Money in, money out, or a transfer.", transactionTypes...),
		"category":   text("A category value from list-options."),
		"account_id": property("integer", "An account from list-options, either end of a transfer."),
		"client_id":  property("integer", "A client from list-clients."),
		"drafts":     property("boolean", "True for only drafts, false to leave them out."),
		"search":     text("Words in the name, description or note."),
		"limit":      map[string]any{"type": "integer", "minimum": 1, "maximum": 200, "description": "How many, 50 by default."},
		"offset":     map[string]any{"type": "integer", "minimum": 0, "description": "How many to skip."},
	})
}

func (ListTransactions) Handle(r *mcp.Request) (*mcp.Response, error) {
	filter, err := r.Bind[listTransactions]()
	if err != nil {
		return nil, err
	}

	found, err := llcTransactions(r)
	if err != nil {
		return nil, err
	}

	search := strings.ToLower(strings.TrimSpace(filter.Search))
	found = slices.DeleteFunc(found, func(t models.Transaction) bool {
		words := strings.ToLower(t.Name() + " " + deref(t.Description) + " " + deref(t.Note))

		return filter.From != nil && t.Date.Before(*filter.From) ||
			filter.To != nil && t.Date.After(*filter.To) ||
			filter.Type != "" && string(t.Type) != filter.Type ||
			filter.Category != "" && string(deref(t.Category)) != filter.Category ||
			filter.AccountID != 0 && deref(t.AccountID) != filter.AccountID && deref(t.ToAccountID) != filter.AccountID ||
			filter.ClientID != 0 && deref(t.ClientID) != filter.ClientID ||
			filter.Drafts != nil && t.IsDraft != *filter.Drafts ||
			!strings.Contains(words, search)
	})

	limit := filter.Limit
	if limit == 0 {
		limit = defaultLimit
	}

	page := []transaction{}
	for _, t := range found[min(filter.Offset, len(found)):min(filter.Offset+limit, len(found))] {
		page = append(page, describe(t))
	}

	return mcp.Structured(map[string]any{"total": len(found), "transactions": page}), nil
}

type GetTransaction struct{ readOnly }

func (GetTransaction) Description() string {
	return "Gets one transaction of the LLC."
}

func (GetTransaction) Schema() mcp.Schema {
	return object(map[string]any{"id": property("integer", "The transaction's ID.")}, "id")
}

func (GetTransaction) Handle(r *mcp.Request) (*mcp.Response, error) {
	input, err := r.Bind[struct {
		ID int64 `json:"id"`
	}]()
	if err != nil {
		return nil, err
	}

	found, err := llcTransactions(r)
	if err != nil {
		return nil, err
	}

	i := slices.IndexFunc(found, func(t models.Transaction) bool { return t.ID == input.ID })
	if i < 0 {
		return mcp.Error("There's no transaction with this ID."), nil
	}

	return mcp.Structured(describe(found[i])), nil
}

type CreateTransaction struct{}

func (CreateTransaction) Description() string {
	return "Adds a transaction to the LLC's books, with the same rules as the form in Floki: money in, money out, " +
		"or a transfer between two accounts. It can't be changed or deleted from here, so confirm the details with " +
		"the user first, and don't call it twice for the same money. A day in a locked month is refused."
}

func (CreateTransaction) Annotations() mcp.ToolAnnotations {
	return mcp.ToolAnnotations{Destructive: new(false), OpenWorld: new(false)}
}

func (CreateTransaction) Schema() mcp.Schema {
	return confirming(object(map[string]any{
		"type":          text("in is money that came in, out is money that went out, transfer is between two accounts.", transactionTypes...),
		"date":          text("The day that the money moved, as YYYY-MM-DD."),
		"amount":        property("number", "In the currency of the account, above zero, like 25.50."),
		"account_id":    property("integer", "The account from list-options. Leave it out only for an expense that the owner paid personally."),
		"currency":      text("Only needed without an account: what the owner paid in.", models.TransactionCurrencies...),
		"fee":           property("number", "What the account was charged as well, or what was kept of money that came in."),
		"to_account_id": property("integer", "For a transfer: the account that the money arrives in."),
		"to_amount":     property("number", "For a transfer to another currency: what arrived, in that currency."),
		"category":      text("A category value from list-options. Needed for money in or out, unless it's a draft. Not for transfers.", categoryValues()...),
		"client_id":     property("integer", "A saved client from list-clients."),
		"counterparty":  text("Who paid or got paid, when it isn't a saved client."),
		"description":   text("What it was for, up to 255 characters."),
		"note":          text("Anything else, up to 2000 characters."),
		"is_draft":      property("boolean", "For details still missing: it counts in the balances but not yet in the numbers."),
		"usd_rate":      property("number", "Dollars for one unit of a currency other than USD or MAD. By default the latest rate in the books."),
		"mad_rate":      property("number", "Dirhams for one dollar. By default the latest rate in the books."),
	}, "type", "date", "amount"))
}

func categoryValues() []string {
	values := make([]string, len(models.Categories))
	for i, category := range models.Categories {
		values[i] = string(category.Value)
	}

	return values
}

func (CreateTransaction) Handle(r *mcp.Request) (*mcp.Response, error) {
	return gate(r, CreateTransaction{})
}

func (CreateTransaction) Apply(r *mcp.Request) (map[string]any, string, error) {
	form, data, problem, err := read(r)
	if err != nil || problem != "" {
		return nil, problem, err
	}

	added, failed, err := transactions.Add(r, form, data)
	if err != nil {
		return nil, "", err
	}

	if len(failed) > 0 {
		return nil, explain(failed), nil
	}

	if err := model.Load(r, &added, "client"); err != nil {
		return nil, "", err
	}

	return map[string]any{"added": describe(added)}, "", nil
}

func (CreateTransaction) Preview(r *mcp.Request) ([]Line, map[string]any, string, error) {
	preview, arguments, problem, err := Preview(r)
	if err != nil || problem != "" {
		return nil, nil, problem, err
	}

	lines, err := TransactionLines(r, preview)

	return lines, arguments, "", err
}

// Preview is the transaction that create-transaction would add, without adding it. The problem says why it would be
// refused. The rates that were taken from the books are returned as arguments, so that adding it later saves what
// was shown.
func Preview(r *mcp.Request) (models.Transaction, map[string]any, string, error) {
	var none models.Transaction

	form, data, problem, err := read(r)
	if err != nil || problem != "" {
		return none, nil, problem, err
	}

	preview, failed, err := transactions.Check(r, form, data)
	if err != nil || len(failed) > 0 {
		return none, nil, explain(failed), err
	}

	arguments := maps.Clone(r.Arguments())
	for _, name := range []string{"mad_rate", "usd_rate"} {
		if rate, ok := data[name]; ok {
			arguments[name] = rate
		}
	}

	return preview, arguments, "", nil
}

func explain(failed validation.Errors) string {
	messages := []string{"Nothing was added."}
	for _, field := range failed {
		messages = append(messages, field.Field+": "+strings.Join(field.Messages, " "))
	}

	return strings.Join(messages, "\n")
}

// read turns the arguments of create-transaction into the form and what it was filled with.
func read(r *mcp.Request) (*transactions.SaveTransaction, map[string]any, string, error) {
	data := map[string]any{}
	for name, value := range r.Arguments() {
		if words, ok := value.(string); ok {
			value = strings.TrimSpace(words)
		}
		if value != nil && value != "" {
			data[name] = value
		}
	}

	// The form ignores these for the other types, so they're refused rather than lost without a word.
	transfer := data["type"] == string(models.Transfer)
	for _, name := range []string{"to_account_id", "to_amount", "category", "client_id", "counterparty"} {
		forTransfer := strings.HasPrefix(name, "to_")
		if _, ok := data[name]; ok && transfer != forTransfer {
			return nil, nil, name + " doesn't go with this type of transaction.", nil
		}
	}

	for _, name := range []string{"amount", "fee", "to_amount"} {
		if amount, ok := data[name].(float64); ok {
			value, exact := cents(amount)
			if !exact {
				return nil, nil, name + " can't have more than two decimals.", nil
			}
			data[name] = value
		}
	}

	if day, ok := data["date"].(string); ok {
		if _, err := date.Parse(day); err != nil {
			return nil, nil, "date must be a day, as YYYY-MM-DD.", nil
		}
	}

	if problem, err := fillFromBooks(r, data); err != nil || problem != "" {
		return nil, nil, problem, err
	}

	encoded, err := json.Marshal(data)
	if err != nil {
		return nil, nil, "", err
	}

	var form transactions.SaveTransaction
	if err := json.Unmarshal(encoded, &form); err != nil {
		return nil, nil, "The arguments are invalid.", nil
	}

	return &form, data, "", nil
}

// fillFromBooks starts the rates the way that the form does, from the latest transactions, and checks that a given
// currency is the account's, as the form would use the account's whatever was said.
func fillFromBooks(ctx context.Context, data map[string]any) (string, error) {
	found, err := llcTransactions(ctx)
	if err != nil {
		return "", err
	}

	currency, _ := data["currency"].(string)

	if id, ok := data["account_id"].(float64); ok {
		llc, ok, err := organization(ctx, models.LLC)
		if err != nil {
			return "", err
		}
		if ok {
			accounts, err := actions.FindAccounts(ctx, &llc)
			if err != nil {
				return "", err
			}

			for _, account := range accounts {
				if float64(account.ID) != id {
					continue
				}
				if currency != "" && currency != account.Currency {
					return "The account is in " + account.Currency + ", not " + currency + ".", nil
				}
				currency = account.Currency
			}
		}
	}

	if _, ok := data["mad_rate"]; !ok && len(found) > 0 {
		data["mad_rate"] = found[0].MADRate
	}

	if _, ok := data["usd_rate"]; !ok && currency != "" && currency != "USD" && currency != "MAD" {
		if i := slices.IndexFunc(found, func(t models.Transaction) bool { return t.Currency == currency }); i >= 0 {
			data["usd_rate"] = found[i].USDRate
		} else {
			rates, err := actions.ExchangeRates(ctx)
			if err != nil {
				return "", err
			}
			if rate, ok := rates[currency]; ok {
				data["usd_rate"] = rate
			}
		}
	}

	return "", nil
}

func deref[T any](value *T) (zero T) {
	if value == nil {
		return zero
	}

	return *value
}
