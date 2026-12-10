package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/queue"
	"go.laravel.com/session"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	graft "github.com/scalpels-app/graft-go"
	"github.com/scalpels-app/graft-go/php"
)

func Options(phpApp *php.App) laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Bare:     routes.PHP(phpApp),
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(graft.RememberCookie{}, auth.Session[models.User]{})
		},
		Views: resources.Views,

		// Go's database and redis drivers read and write Laravel Classic's
		// sessions, cache and jobs in Laravel Classic's formats, so
		// SESSION_DRIVER, CACHE_STORE and QUEUE_CONNECTION pick the same
		// storage for both apps.
		SessionStores: map[string]session.Store{
			"database": graft.SessionStore{},
			"redis":    graft.RedisSessionStore{},
		},
		CacheStores: map[string]cache.Store{
			"database": graft.CacheStore{Table: "cache", LockTable: "cache_locks"},
			"redis":    graft.RedisCacheStore{},
		},
		Configure: func(cfg *config.Config, env *config.Env) {
			// Both apps name cache keys with Laravel Classic's prefix, and
			// reach Redis through Laravel Classic's REDIS_HOST variables.
			cfg.Cache.Prefix = env.String("CACHE_PREFIX", graft.CachePrefix(env.String("APP_NAME", "Laravel")))
			graft.ConfigureRedis(cfg)
			graft.ConfigureDatabase(cfg)
		},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		// graft:check compares these with the PHP app.
		Commands:  append(commands.All, &graft.Check{Jobs: jobs.All, Commands: commands.All}),
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,
		// Go's worker takes the "go" queue, where scalpels/graft sends the
		// PHP jobs marked #[Ported], and where Go's own dispatches land.
		QueueConnections: map[string]queue.Connection{
			"database": {Driver: graft.Queue{Table: "jobs", FailedTable: "failed_jobs", Connection: "database"}, Queue: graft.QueueName},
			"redis":    {Driver: graft.RedisQueue{FailedTable: "failed_jobs", Connection: "redis"}, Queue: graft.QueueName},
		},

		Services: laravel.BuildServices(services.New),
	}
}
