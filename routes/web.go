package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/account"
	"app/handlers/guestbook"
	"app/handlers/sessions"
)

// Web holds the routes moved from the Laravel PHP app. Every other request
// falls through to it (see PHP).
func Web(route *routing.Router, cfg *config.Config) {
	route = route.Middleware(servedByGo{})

	route.Get("/go/guestbook", guestbook.Index)
	route.Post("/guestbook", guestbook.Store)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/go/account", account.Show)
	})
}

type servedByGo struct{}

func (servedByGo) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	res.Header.Set("X-Served-By", "go")
	return res
}
