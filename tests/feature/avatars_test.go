package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanUploadReplaceAndRemoveTheirPhoto(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)

	first := uploadAvatar(t, client, &user, 64)
	client.Disk("local").AssertExists(first)
	client.ActingAs(&user).Get("/settings/profile").AssertProp("auth.user.avatar_path", first)

	second := uploadAvatar(t, client, &user, 128)
	client.Disk("local").AssertExists(second).AssertMissing(first)

	client.ActingAs(&user).Delete("/settings/avatar").AssertRedirect("/settings/profile")
	client.Disk("local").AssertMissing(second)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "avatar_path": nil})
}

func TestPhotosMustBeSmallImages(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)

	tooLarge := webtest.FakeImage("avatar", "large.png", 8, 8)
	tooLarge.Content = append(tooLarge.Content, make([]byte, 2049*1024)...)
	script := webtest.File{Field: "avatar", Name: "photo.svg", Content: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script/></svg>`)}

	client.ActingAs(&user).Upload("/settings/avatar", nil).AssertInvalid("avatar")
	client.ActingAs(&user).Upload("/settings/avatar", nil, tooLarge).AssertInvalid("avatar")
	client.ActingAs(&user).Upload("/settings/avatar", nil, script).AssertInvalid("avatar")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "avatar_path": nil})
}

func TestOnlyLoggedInUsersSeePhotos(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	path := uploadAvatar(t, client, &user, 64)

	client.ActingAs(&user).Get("/"+path).AssertOK().
		AssertHeader("Content-Type", "image/png").
		AssertHeader("Cache-Control", "private, max-age=31536000, immutable")
	client.ActingAs(&user).Get("/avatars/missing.png").AssertNotFound()

	client.NewBrowser().Get("/" + path).AssertRedirect("/login")
	client.NewBrowser().Upload("/settings/avatar", nil).AssertRedirect("/login")
}

func TestDeletingAnAccountDeletesItsPhoto(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	path := uploadAvatar(t, client, &user, 64)

	client.ActingAs(&user).
		DeleteJSON("/settings/profile", map[string]string{"password": "password"}).
		AssertRedirect("/")
	client.Disk("local").AssertMissing(path)
}

func uploadAvatar(t *testing.T, client *laraveltest.Client, user *models.User, size int) string {
	t.Helper()

	client.ActingAs(user).
		Upload("/settings/avatar", nil, webtest.FakeImage("avatar", "me.png", size, size)).
		AssertRedirect("/settings/profile")

	stored, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.AvatarPath == nil {
		t.Fatal("the user has no photo")
	}
	user.AvatarPath = stored.AvatarPath

	return *stored.AvatarPath
}
