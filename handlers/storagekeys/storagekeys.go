package storagekeys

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

type SaveStorageKey struct {
	Name            string  `json:"name"`
	Tag             *string `json:"tag"`
	Endpoint        *string `json:"endpoint"`
	Bucket          *string `json:"bucket"`
	AccessKeyID     string  `json:"access_key_id"`
	SecretAccessKey string  `json:"secret_access_key"`
	Notes           *string `json:"notes"`
}

func (f *SaveStorageKey) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Tag, rule.Max(255)),
		rule.Field(&f.Endpoint, rule.Max(255), rule.URLSchemes("https", "http")),
		rule.Field(&f.Bucket, rule.Max(255)),
		rule.Field(&f.AccessKeyID, rule.Required, rule.Max(255)).Label("access key ID"),
		rule.Field(&f.SecretAccessKey, rule.Required, rule.Max(1000)),
		rule.Field(&f.Notes, rule.Max(5000)),
	)
}

func (f *SaveStorageKey) fill(key *models.StorageKey) {
	key.Name = f.Name
	key.Tag = f.Tag
	key.Endpoint = f.Endpoint
	key.Bucket = f.Bucket
	key.AccessKeyID = crypt.NewEncrypted(f.AccessKeyID)
	key.SecretAccessKey = crypt.NewEncrypted(f.SecretAccessKey)
	key.Notes = nil

	if f.Notes != nil {
		key.Notes = new(crypt.NewEncrypted(*f.Notes))
	}
}

type listedStorageKey struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Tag      *string `json:"tag"`
	Endpoint *string `json:"endpoint"`
	Bucket   *string `json:"bucket"`
}

type openedStorageKey struct {
	models.StorageKey

	AccessKeyID     string  `json:"access_key_id"`
	SecretAccessKey string  `json:"secret_access_key"`
	Notes           *string `json:"notes"`
}

func Index(r *web.Request) *web.Response {
	keys, err := model.Related[models.StorageKey](models.CurrentUser(r), "storage_keys").
		OrderByRaw("lower(name)").OrderBy("id").
		Select("id", "name", "tag", "endpoint", "bucket").
		Get[listedStorageKey](r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Storage keys"})

	return inertia.Render("vault/StorageKeys", inertia.Props{"storageKeys": keys})
}

func Show(r *web.Request) *web.Response {
	key, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: key.Name})

	if !vaultunlocks.IsUnlocked(r) {
		return vaultunlocks.Locked(r, key.Name)
	}

	tags, err := model.Related[models.StorageKey](models.CurrentUser(r), "storage_keys").
		WhereNotNull("tag").Distinct().OrderBy("tag").
		Pluck[string](r, "tag")
	if err != nil {
		return web.Fail(err)
	}

	opened := openedStorageKey{
		StorageKey:      key,
		AccessKeyID:     key.AccessKeyID.Value,
		SecretAccessKey: key.SecretAccessKey.Value,
	}
	if key.Notes != nil {
		opened.Notes = &key.Notes.Value
	}

	return inertia.Render("vault/StorageKey", inertia.Props{"storageKey": opened, "tags": tags})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveStorageKey]()
	if err != nil {
		return web.Fail(err)
	}

	var key models.StorageKey
	form.fill(&key)

	if err := model.CreateRelated(r, models.CurrentUser(r), "storage_keys", &key); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Storage key saved")

	return web.RedirectRoute("storage-keys.index")
}

func Update(r *web.Request) *web.Response {
	key, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if !vaultunlocks.IsUnlocked(r) {
		return stayLocked(r, key)
	}

	form, err := r.Validate[SaveStorageKey]()
	if err != nil {
		return web.Fail(err)
	}

	form.fill(&key)

	if err := model.Save(r, &key); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Storage key saved")

	return web.RedirectRoute("storage-keys.show", "key", key.ID)
}

func Destroy(r *web.Request) *web.Response {
	key, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if !vaultunlocks.IsUnlocked(r) {
		return stayLocked(r, key)
	}

	if err := model.Delete(r, &key); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Storage key deleted")

	return web.RedirectRoute("storage-keys.index")
}

// stayLocked sends the user to the key, which asks to unlock the vault before anything in it changes.
func stayLocked(r *web.Request, key models.StorageKey) *web.Response {
	inertia.Flash(r, "toast", "Unlock the vault to change this storage key.")

	return web.RedirectRoute("storage-keys.show", "key", key.ID)
}

func find(r *web.Request) (models.StorageKey, error) {
	return model.Related[models.StorageKey](models.CurrentUser(r), "storage_keys").FromRoute(r, "key")
}
