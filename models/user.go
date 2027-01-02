package models

import (
	"context"
	"strconv"
	"time"
	"uuid"

	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mail"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	AvatarPath      *string    `json:"avatar_path"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	PasskeyUserID   uuid.UUID  `json:"-" db:",default"`
	// DashboardCards is nil until the user arranges the dashboard.
	DashboardCards *db.JSON[[]DashboardCard] `json:"-"`
	CreatedAt      time.Time                 `json:"created_at"`
	UpdatedAt      time.Time                 `json:"updated_at"`

	Passkeys         []Passkey         `json:"-" model:"has_many"`
	Alerts           []Alert           `json:"-" model:"has_many"`
	Organizations    []Organization    `json:"-" model:"has_many"`
	Documents        []Document        `json:"-" model:"has_many_through,through=organizations.documents"`
	Accounts         []Account         `json:"-" model:"has_many_through,through=organizations.accounts"`
	InvoiceDesigns   []InvoiceDesign   `json:"-" model:"has_many_through,through=organizations.invoice_designs"`
	ExpenseSheets    []ExpenseSheet    `json:"-" model:"has_many_through,through=organizations.expense_sheets"`
	Loans            []Loan            `json:"-" model:"has_many_through,through=organizations.loans"`
	Incomes          []Income          `json:"-" model:"has_many_through,through=organizations.incomes"`
	Invoices         []Invoice         `json:"-" model:"has_many_through,through=organizations.invoices"`
	Transactions     []Transaction     `json:"-" model:"has_many_through,through=organizations.transactions"`
	Clients          []Client          `json:"-" model:"has_many"`
	Logins           []Login           `json:"-" model:"has_many"`
	StorageKeys      []StorageKey      `json:"-" model:"has_many"`
	EmailAccounts    []EmailAccount    `json:"-" model:"has_many"`
	CloudflareTokens []CloudflareToken `json:"-" model:"has_many"`
	Servers          []Server          `json:"-" model:"has_many"`
	PersonalExpenses []PersonalExpense `json:"-" model:"has_many"`
	WhatsappClients  []WhatsappClient  `json:"-" model:"has_many"`
	WhatsappNumbers  []WhatsappNumber  `json:"-" model:"has_many"`

	ElectricitySetting    *ElectricitySetting    `json:"-" model:"has_one"`
	ElectricityStatements []ElectricityStatement `json:"-" model:"has_many"`
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

// WebAuthnID is text because some password managers corrupt raw bytes, which breaks later logins.
func (u User) WebAuthnID() []byte {
	return []byte(u.PasskeyUserID.String())
}

func (u User) WebAuthnName() string {
	return u.Email
}

func (u User) WebAuthnDisplayName() string {
	return u.Name
}

// WebAuthnCredentials returns the credentials of the loaded passkeys.
func (u User) WebAuthnCredentials() []webauthn.Credential {
	credentials := make([]webauthn.Credential, len(u.Passkeys))
	for i, passkey := range u.Passkeys {
		credentials[i] = passkey.Credential.Value
	}

	return credentials
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// AuthIdentifier must stay the decimal ID, which existing sessions hold.
func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) HasVerifiedEmail() bool {
	return u.EmailVerifiedAt != nil
}

func (u User) EmailForVerification() string {
	return u.Email
}
