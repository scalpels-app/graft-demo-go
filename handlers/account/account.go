package account

import (
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	return web.View("account", map[string]any{
		"User":      models.CurrentUser(r),
		"SessionID": r.Session().ID()[:8],
	})
}
