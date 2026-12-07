package emailaccounts

import (
	"go.laravel.com/crypt"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/vaultunlocks"
	"app/models"
)

// hostname is a name like smtp.example.com, or an address like 192.168.1.10.
const hostname = `^[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?)*$`

type SaveEmailAccount struct {
	Name       string                 `json:"name"`
	Provider   models.EmailProvider   `json:"provider"`
	Host       *string                `json:"host"`
	Port       *int                   `json:"port"`
	Encryption *models.SMTPEncryption `json:"encryption"`
	Username   *string                `json:"username"`
	Password   *string                `json:"password"`
	APIKey     *string                `json:"api_key"`
	Domain     *string                `json:"domain"`
	Notes      *string                `json:"notes"`
}

func (f *SaveEmailAccount) Rules() validation.Rules {
	isSMTP := f.Provider == models.SMTP

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Provider, rule.Required, rule.In(models.EmailProviders...)),
		rule.Field(&f.Host, rule.When(isSMTP, rule.Required, rule.Max(255),
			rule.Regex(hostname).Message("Enter a host like smtp.example.com."))),
		rule.Field(&f.Port, rule.When(isSMTP, rule.Required, rule.Between(1, 65535))),
		rule.Field(&f.Encryption, rule.When(isSMTP, rule.Required, rule.In(models.SMTPEncryptions...))),
		rule.Field(&f.Username, rule.When(isSMTP, rule.Max(255))),
		rule.Field(&f.Password, rule.When(isSMTP, rule.Max(1000))),
		rule.Field(&f.APIKey, rule.When(!isSMTP, rule.Required, rule.Max(1000))).Label("API key"),
		rule.Field(&f.Domain, rule.When(f.Provider == models.Resend, rule.Required, rule.Max(255),
			rule.Regex(hostname).Message("Enter a domain like example.com."))),
		rule.Field(&f.Notes, rule.Max(5000)),
	)
}

// fill keeps only what the provider uses, so a key of Resend doesn't stay behind on an account that moved to SMTP.
func (f *SaveEmailAccount) fill(account *models.EmailAccount) {
	*account = models.EmailAccount{
		ID: account.ID, UserID: account.UserID, CreatedAt: account.CreatedAt,
		Name: f.Name, Provider: f.Provider, Notes: encrypted(f.Notes),
	}

	switch f.Provider {
	case models.SMTP:
		account.Host = f.Host
		account.Port = f.Port
		account.Encryption = f.Encryption
		account.Username = encrypted(f.Username)
		account.Password = encrypted(f.Password)
	case models.Resend:
		account.APIKey = encrypted(f.APIKey)
		account.Domain = f.Domain
	case models.Brevo:
		account.APIKey = encrypted(f.APIKey)
	}
}

func encrypted(value *string) *crypt.Encrypted[string] {
	if value == nil {
		return nil
	}

	return new(crypt.NewEncrypted(*value))
}

func decrypted(value *crypt.Encrypted[string]) *string {
	if value == nil {
		return nil
	}

	return &value.Value
}

type listedEmailAccount struct {
	ID       int64                `json:"id"`
	Name     string               `json:"name"`
	Provider models.EmailProvider `json:"provider"`
	Host     *string              `json:"host"`
	Domain   *string              `json:"domain"`
}

type openedEmailAccount struct {
	models.EmailAccount

	Username *string `json:"username"`
	Password *string `json:"password"`
	APIKey   *string `json:"api_key"`
	Notes    *string `json:"notes"`
}

func Index(r *web.Request) *web.Response {
	accounts, err := model.Related[models.EmailAccount](models.CurrentUser(r), "email_accounts").
		OrderByRaw("lower(name)").OrderBy("id").
		Select("id", "name", "provider", "host", "domain").
		Get[listedEmailAccount](r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Email"})

	return inertia.Render("vault/EmailAccounts", inertia.Props{"emailAccounts": accounts})
}

func Show(r *web.Request) *web.Response {
	account, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: account.Name})

	if !vaultunlocks.IsUnlocked(r) {
		return vaultunlocks.Locked(r, account.Name)
	}

	return inertia.Render("vault/EmailAccount", inertia.Props{"emailAccount": openedEmailAccount{
		EmailAccount: account,
		Username:     decrypted(account.Username),
		Password:     decrypted(account.Password),
		APIKey:       decrypted(account.APIKey),
		Notes:        decrypted(account.Notes),
	}})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveEmailAccount]()
	if err != nil {
		return web.Fail(err)
	}

	var account models.EmailAccount
	form.fill(&account)

	if err := model.CreateRelated(r, models.CurrentUser(r), "email_accounts", &account); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Email account saved")

	return web.RedirectRoute("email-accounts.index")
}

func Update(r *web.Request) *web.Response {
	account, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if !vaultunlocks.IsUnlocked(r) {
		return stayLocked(r, account)
	}

	form, err := r.Validate[SaveEmailAccount]()
	if err != nil {
		return web.Fail(err)
	}

	form.fill(&account)

	if err := model.Save(r, &account); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Email account saved")

	return web.RedirectRoute("email-accounts.show", "account", account.ID)
}

func Destroy(r *web.Request) *web.Response {
	account, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if !vaultunlocks.IsUnlocked(r) {
		return stayLocked(r, account)
	}

	if err := model.Delete(r, &account); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Email account deleted")

	return web.RedirectRoute("email-accounts.index")
}

// stayLocked sends the user to the account, which asks to unlock the vault before anything in it changes.
func stayLocked(r *web.Request, account models.EmailAccount) *web.Response {
	inertia.Flash(r, "toast", "Unlock the vault to change this email account.")

	return web.RedirectRoute("email-accounts.show", "account", account.ID)
}

func find(r *web.Request) (models.EmailAccount, error) {
	return model.Related[models.EmailAccount](models.CurrentUser(r), "email_accounts").FromRoute(r, "account")
}
