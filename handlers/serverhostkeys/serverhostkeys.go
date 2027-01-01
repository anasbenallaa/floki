package serverhostkeys

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/vaultunlocks"
	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	server, err := model.Related[models.Server](models.CurrentUser(r), "servers").FromRoute(r, "server")
	if err != nil {
		return web.Fail(err)
	}

	if !vaultunlocks.IsUnlocked(r) {
		if r.WantsJSON() {
			return web.JSON(map[string]string{"message": "Unlock the vault to reset the pinned host key."}).WithStatus(http.StatusLocked)
		}
		inertia.Flash(r, "toast", "Unlock the vault to reset the pinned host key.")
		return web.RedirectRoute("servers.show", "server", server.ID)
	}

	server.HostKeyFingerprint = nil
	server.HostKeyAlgorithm = nil
	server.HostKeyPinnedAt = nil

	if err := model.Save(r, &server); err != nil {
		return web.Fail(err)
	}

	if r.WantsJSON() {
		return web.JSON(map[string]string{"status": "reset"})
	}

	inertia.Flash(r, "toast", "Pinned host key reset")

	return web.Back()
}
