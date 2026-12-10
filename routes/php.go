package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"github.com/scalpels-app/graft-go/php"
)

// PHP hands every request the Go app hasn't claimed to the Laravel PHP app.
// A wildcard is the least specific route, so a route in web.go or api.go
// that matches a request wins over it, and a method web.go doesn't claim
// on a path still reaches PHP.
func PHP(app *php.App) func(route *routing.Router, cfg *config.Config) {
	return func(route *routing.Router, cfg *config.Config) {
		// Octane opt-in: routes known to be safe under Laravel Octane run in
		// its workers, which keep the app booted between requests. Add a
		// route here once its code passes in Octane; remove it to roll back.
		route.Handle("GET /guestbook", app.Octane)
		route.Handle("GET /runtime", app.Octane)

		// Named so auth.Authenticate sends guests to the PHP login page...
		route.Handle("GET /login", app.Classic).Name("login")
		route.Handle("/", app.Classic)
		route.Handle("/{path...}", app.Classic)
	}
}
