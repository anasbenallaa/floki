package cloudflaretokens

import (
	"errors"

	"go.laravel.com/crypt"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/cloudflare"
	"app/handlers/buckets"
	"app/handlers/vaultunlocks"
	"app/models"
)

type SaveCloudflareToken struct {
	Name      string  `json:"name"`
	Tag       *string `json:"tag"`
	Token     string  `json:"token"`
	AccountID *string `json:"account_id"`
	Notes     *string `json:"notes"`
}

func (f *SaveCloudflareToken) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Tag, rule.Max(255)),
		rule.Field(&f.Token, rule.Required, rule.Max(1000)).Label("API token"),
		rule.Field(&f.AccountID, cloudflare.AccountIDRule),
		rule.Field(&f.Notes, rule.Max(5000)),
	)
}

// fill asks Cloudflare for the ID of a token that's new, which R2 needs along with the token.
func (f *SaveCloudflareToken) fill(r *web.Request, token *models.CloudflareToken) error {
	account := cloudflare.AccountID(f.AccountID)
	if token.TokenID == "" || token.Token.Value != f.Token || !token.Opens(account) {
		id, err := cloudflare.New(f.Token, account).TokenID(r)
		if err != nil {
			return err
		}
		token.TokenID = id
	}

	token.Name = f.Name
	token.Tag = f.Tag
	token.Token = crypt.NewEncrypted(f.Token)
	token.AccountID = nil
	if account != "" {
		token.AccountID = &account
	}
	token.Notes = nil
	if f.Notes != nil {
		token.Notes = new(crypt.NewEncrypted(*f.Notes))
	}

	return nil
}

type listedCloudflareToken struct {
	ID   int64   `json:"id"`
	Name string  `json:"name"`
	Tag  *string `json:"tag"`
}

type openedCloudflareToken struct {
	models.CloudflareToken

	Token string  `json:"token"`
	Notes *string `json:"notes"`
}

func Index(r *web.Request) *web.Response {
	tokens, err := model.Related[models.CloudflareToken](models.CurrentUser(r), "cloudflare_tokens").
		OrderByRaw("lower(name)").OrderBy("id").
		Select("id", "name", "tag").
		Get[listedCloudflareToken](r)
	if err != nil {
		return web.Fail(err)
	}

	tags, err := buckets.Tags(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Cloudflare"})

	return inertia.Render("vault/CloudflareTokens", inertia.Props{"cloudflareTokens": tokens, "tags": tags})
}

func Show(r *web.Request) *web.Response {
	token, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: token.Name})

	if !vaultunlocks.IsUnlocked(r) {
		return vaultunlocks.Locked(r, token.Name)
	}

	tags, err := buckets.Tags(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	opened := openedCloudflareToken{CloudflareToken: token, Token: token.Token.Value}
	if token.Notes != nil {
		opened.Notes = &token.Notes.Value
	}

	return inertia.Render("vault/CloudflareToken", inertia.Props{"cloudflareToken": opened, "tags": tags})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveCloudflareToken]()
	if err != nil {
		return web.Fail(err)
	}

	var token models.CloudflareToken
	if err := form.fill(r, &token); err != nil {
		return refused(err)
	}

	if err := model.CreateRelated(r, models.CurrentUser(r), "cloudflare_tokens", &token); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Cloudflare token saved")

	return web.RedirectRoute("cloudflare-tokens.index")
}

func Update(r *web.Request) *web.Response {
	token, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if !vaultunlocks.IsUnlocked(r) {
		return stayLocked(r, token)
	}

	form, err := r.Validate[SaveCloudflareToken]()
	if err != nil {
		return web.Fail(err)
	}

	if err := form.fill(r, &token); err != nil {
		return refused(err)
	}

	if err := model.Save(r, &token); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Cloudflare token saved")

	return web.RedirectRoute("cloudflare-tokens.show", "token", token.ID)
}

func Destroy(r *web.Request) *web.Response {
	token, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if !vaultunlocks.IsUnlocked(r) {
		return stayLocked(r, token)
	}

	if err := model.Delete(r, &token); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Cloudflare token deleted")

	return web.RedirectRoute("cloudflare-tokens.index")
}

// refused keeps the form open with why Cloudflare didn't take the token.
func refused(err error) *web.Response {
	problem, isProblem := buckets.Problem(err)
	if !isProblem {
		return web.Fail(err)
	}
	if declined, isDeclined := errors.AsType[*cloudflare.Error](err); isDeclined {
		problem = "Cloudflare didn't take the token: " + declined.Message
	}

	var invalid validation.Errors
	invalid.Add("token", problem)

	return web.InvalidErrors(invalid)
}

// stayLocked sends the user to the token, which asks to unlock the vault before anything in it changes.
func stayLocked(r *web.Request, token models.CloudflareToken) *web.Response {
	inertia.Flash(r, "toast", "Unlock the vault to change this Cloudflare token.")

	return web.RedirectRoute("cloudflare-tokens.show", "token", token.ID)
}

func find(r *web.Request) (models.CloudflareToken, error) {
	return model.Related[models.CloudflareToken](models.CurrentUser(r), "cloudflare_tokens").FromRoute(r, "token")
}
