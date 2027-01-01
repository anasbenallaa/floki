package serverterminaltickets

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/vaultunlocks"
	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	server, err := model.Related[models.Server](models.CurrentUser(r), "servers").FromRoute(r, "server")
	if err != nil {
		return web.Fail(err)
	}

	if !vaultunlocks.IsUnlockedWithin(r, vaultunlocks.TerminalUnlockDuration) {
		return web.JSON(map[string]string{
			"message": "Re-authentication required. Unlock the vault to open a terminal.",
		}).WithStatus(http.StatusLocked)
	}

	user := models.CurrentUser(r)
	ticket, expiresAt, err := services.From(r).SSHTickets.Issue(user.ID, server.ID, r.Session().ID())
	if err != nil {
		return web.Fail(err)
	}

	res := web.JSON(map[string]any{
		"ticket":     ticket,
		"expires_at": expiresAt,
	})
	res.Header.Set("Cache-Control", "no-store")
	return res
}
