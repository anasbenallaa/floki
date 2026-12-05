package logins

import (
	"context"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/vaultunlocks"
	"app/models"
)

type SaveLogin struct {
	Websites []string `json:"websites"`
	Username *string  `json:"username"`
	Password string   `json:"password"`
	Notes    *string  `json:"notes"`
}

func (f *SaveLogin) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Websites, rule.Required, rule.Max(20), rule.Each(
			rule.Required.Message("Enter a website, like example.com."),
			rule.Max(255),
			rule.Func(validateWebsite),
		).Label("website")),
		rule.Field(&f.Username, rule.Max(255)).Label("username or email"),
		rule.Field(&f.Password, rule.Required, rule.Max(1000)),
		rule.Field(&f.Notes, rule.Max(5000)),
	)
}

func (f *SaveLogin) fill(login *models.Login) {
	login.Websites.V = normalizeWebsites(f.Websites)
	login.Username = f.Username
	login.Password = crypt.NewEncrypted(f.Password)
	login.Notes = nil

	if f.Notes != nil {
		login.Notes = new(crypt.NewEncrypted(*f.Notes))
	}
}

type listedLogin struct {
	ID       int64             `json:"id"`
	Websites db.JSON[[]string] `json:"websites"`
	Username *string           `json:"username"`
}

type openedLogin struct {
	models.Login

	Password string  `json:"password"`
	Notes    *string `json:"notes"`
}

func Index(r *web.Request) *web.Response {
	logins, err := model.Related[models.Login](models.CurrentUser(r), "logins").
		OrderByRaw("websites->>0").OrderBy("id").
		Select("id", "websites", "username").
		Get[listedLogin](r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Vault"})

	return inertia.Render("vault/Index", inertia.Props{"logins": logins})
}

func Show(r *web.Request) *web.Response {
	login, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: login.Websites.V[0]})

	if !vaultunlocks.IsUnlocked(r) {
		hasPasskey, err := model.Related[models.Passkey](models.CurrentUser(r), "passkeys").Exists(r)
		if err != nil {
			return web.Fail(err)
		}

		return inertia.Render("vault/Locked", inertia.Props{
			"website":    login.Websites.V[0],
			"hasPasskey": hasPasskey,
		})
	}

	opened := openedLogin{Login: login, Password: login.Password.Value}
	if login.Notes != nil {
		opened.Notes = &login.Notes.Value
	}

	return inertia.Render("vault/Login", inertia.Props{"login": opened})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveLogin]()
	if err != nil {
		return web.Fail(err)
	}

	var login models.Login
	form.fill(&login)

	if err := model.CreateRelated(r, models.CurrentUser(r), "logins", &login); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Login saved")

	return web.RedirectRoute("vault.index")
}

func Update(r *web.Request) *web.Response {
	login, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if !vaultunlocks.IsUnlocked(r) {
		return stayLocked(r, login)
	}

	form, err := r.Validate[SaveLogin]()
	if err != nil {
		return web.Fail(err)
	}

	form.fill(&login)

	if err := model.Save(r, &login); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Login saved")

	return web.RedirectRoute("logins.show", "login", login.ID)
}

func Destroy(r *web.Request) *web.Response {
	login, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if !vaultunlocks.IsUnlocked(r) {
		return stayLocked(r, login)
	}

	if err := model.Delete(r, &login); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Login deleted")

	return web.RedirectRoute("vault.index")
}

// stayLocked sends the user to the login, which asks to unlock the vault before anything in it changes.
func stayLocked(r *web.Request, login models.Login) *web.Response {
	inertia.Flash(r, "toast", "Unlock the vault to change this login.")

	return web.RedirectRoute("logins.show", "login", login.ID)
}

func find(r *web.Request) (models.Login, error) {
	return model.Related[models.Login](models.CurrentUser(r), "logins").FromRoute(r, "login")
}

func validateWebsite(_ context.Context, field validation.Field) error {
	if _, ok := parseWebsite(field.String()); !ok {
		return field.Fail("Enter a website, like example.com.")
	}

	return nil
}

func normalizeWebsites(websites []string) []string {
	var normalized []string
	for _, text := range websites {
		if website, _ := parseWebsite(text); !slices.Contains(normalized, website) {
			normalized = append(normalized, website)
		}
	}

	return normalized
}

// parseWebsite shortens an address to what identifies the website, as a copied one may hold a password or a token.
func parseWebsite(text string) (website string, ok bool) {
	if !strings.Contains(text, "://") {
		text = "https://" + text
	}

	address, err := url.Parse(text)
	if err != nil || address.Scheme != "https" && address.Scheme != "http" {
		return "", false
	}

	host := strings.ToLower(address.Host)
	if !strings.Contains(host, ".") && address.Hostname() != "localhost" {
		return "", false
	}

	website = host + strings.TrimRight(address.EscapedPath(), "/")
	if address.Scheme == "http" {
		website = "http://" + website
	}

	return website, true
}
