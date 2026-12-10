package guestbook

import (
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

type NewEntry struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

func (f *NewEntry) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Message, rule.Required, rule.Max(500)),
	)
}

func Index(r *web.Request) *web.Response {
	entries, err := model.Query[models.Entry]().Latest("id").Limit(20).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	// Shared with the PHP page, through Laravel PHP's cache table...
	total, err := cache.IncrementOrAdd(r, "guestbook:views", 1, 24*time.Hour)
	if err != nil {
		return web.Fail(err)
	}
	heartbeat, _, err := cache.Get[string](r, "scheduler:classic-heartbeat")
	if err != nil {
		return web.Fail(err)
	}

	return web.View("guestbook", map[string]any{
		"TotalViews": total,
		"Heartbeat":  heartbeat,
		"Entries":    entries,
		"Views":      r.Session().Get("views"),
		"Name":       r.Session().Get("name"),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewEntry]()
	if err != nil {
		return web.Fail(err)
	}

	// Whole seconds, as Laravel Classic writes timestamps...
	now := time.Now().UTC().Truncate(time.Second)
	entry := models.Entry{Name: form.Name, Message: form.Message, CreatedAt: now, UpdatedAt: now}
	if err := model.Create(r, &entry); err != nil {
		return web.Fail(err)
	}
	r.Session().Put("name", form.Name)
	if _, err := queue.Dispatch(r, jobs.ThankSigner{Entry: entry}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/guestbook").With("status", "Thanks for signing, "+form.Name+"! (saved by Laravel for Go)")
}
