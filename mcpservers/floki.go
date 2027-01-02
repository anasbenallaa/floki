// Package mcpservers has what AI tools can read and do in Floki over the Model Context Protocol.
package mcpservers

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"strings"

	mcp "github.com/reusserdesign/laravel-go-mcp"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

// Path is where the server answers.
const Path = "/mcp"

// MinTokenLength keeps a token that can be guessed from opening the server.
const MinTokenLength = 32

// Package serves the server behind its tokens. The limit comes first, so it counts wrong tokens as well.
func Package() *mcp.Servers {
	return mcp.New(mcp.Web(Path, Floki(),
		middleware.ThrottlePerMinute(60).WithBucket("mcp"),
		auth.Via(tokenUser),
	))
}

// Floki is the server with its tools. The ones that change something only do it once the change is confirmed.
func Floki() *mcp.Server {
	return &mcp.Server{
		Name:    "Floki",
		Version: "1.0.0",
		Instructions: "Floki keeps the books of a US LLC, in US dollars, and of a self-employed person in Morocco, " +
			"in dirhams. Amounts are in whole units with up to two decimals, like 25.50, not in cents. " +
			"Call list-options before you add a transaction, and confirm the details with the user. " +
			"Locked months can only be unlocked by the user in Floki itself.",
		Tools: []mcp.Tool{
			ListOptions{},
			ListTransactions{},
			GetTransaction{},
			CreateTransaction{},
			RevenueSummary{},
			ListAccounts{},
			ListInvoices{},
			GetInvoice{},
			ListClients{},
			ListExpenses{},
			ListIncome{},
			GetIncome{},
			AddSelfEmployedIncome{},
			GetSelfEmployed{},
			GetExpense{},
			ExpenseBreakdown{},
			AddExpense{},
			ListPersonalExpenses{},
			AddPersonalExpense{},
			GetClient{},
			CreateClient{},
			UpdateClient{},
			GetLLC{},
			ListInvoiceDesigns{},
			UpdateInvoiceDesign{},
			ListElectricityRecords{},
			GetElectricityRecord{},
			AddElectricityRecord{},
			GetUptime{},
			ListLoans{},
			AddLoan{},
			ListWhatsAppNumbers{},
			GetWhatsAppNumber{},
			AddWhatsAppNumber{},
			StartWhatsAppPairing{},
			ListBuckets{},
			ListBucketFiles{},
			GetBucketMetrics{},
			ListVaultEntries{},
		},
		ValidateInput: true,
	}
}

// tokenUser is whom the bearer token stands for: the user of MCP_TOKEN, or the one who made the key in Floki.
// There's nobody for any other token.
func tokenUser(r *web.Request) (*models.User, error) {
	settings := services.From(r).MCP

	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return nil, nil
	}
	if len(settings.Token) >= MinTokenLength && sameToken(token, settings.Token) {
		return findUser(r, settings.UserEmail)
	}

	return keyUser(r, token)
}

// keyUser is the user of a key that wasn't revoked, and notes that the key was used.
func keyUser(ctx context.Context, token string) (*models.User, error) {
	if !strings.HasPrefix(token, actions.MCPKeyPrefix) {
		return nil, nil
	}

	keys, err := model.Query[models.MCPKey]().WhereEq("hash", actions.HashAPIKey(token)).Limit(1).Get(ctx)
	if err != nil || len(keys) == 0 {
		return nil, err
	}

	users, err := model.Query[models.User]().WhereEq("id", keys[0].UserID).Limit(1).Get(ctx)
	if err != nil || len(users) == 0 {
		return nil, err
	}

	// Only for the list on the settings page, so failing to note it doesn't refuse the key...
	_ = model.Update(ctx, &keys[0], db.Values{"last_used_at": date.Now(ctx)})

	return &users[0], nil
}

// sameToken takes the same time whatever differs.
func sameToken(given, expected string) bool {
	a, b := sha256.Sum256([]byte(given)), sha256.Sum256([]byte(expected))

	return subtle.ConstantTimeCompare(a[:], b[:]) == 1
}

// findUser is the user with the email, or the only user of the app when no email is set.
func findUser(ctx context.Context, email string) (*models.User, error) {
	query := model.Query[models.User]().OrderBy("id").Limit(2)
	if email != "" {
		query = query.WhereRaw("lower(email) = ?", strings.ToLower(email))
	}

	users, err := query.Get(ctx)
	if err != nil || len(users) != 1 {
		return nil, err
	}

	return &users[0], nil
}

// organization returns the user's organization of a type, without starting one as the pages do, so that reading
// changes nothing.
func organization(ctx context.Context, kind models.OrganizationType) (models.Organization, bool, error) {
	found, err := model.Query[models.Organization]().
		WhereEq("user_id", models.CurrentUser(ctx).ID).WhereEq("type", kind).
		Limit(1).
		Get(ctx)
	if err != nil || len(found) == 0 {
		return models.Organization{}, false, err
	}

	return found[0], true, nil
}
