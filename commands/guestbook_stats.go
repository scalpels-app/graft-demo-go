package commands

import (
	"cmp"
	"context"
	"runtime"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// GuestbookStats is the Go port of Laravel Classic's guestbook:stats.
type GuestbookStats struct{}

func (*GuestbookStats) Name() string        { return "guestbook:stats" }
func (*GuestbookStats) Description() string { return "Show how many people signed the guestbook" }

func (*GuestbookStats) Run(ctx context.Context, c *console.Console) error {
	total, err := model.Query[models.Entry]().Count(ctx)
	if err != nil {
		return err
	}
	thanked, err := model.Query[models.Entry]().WhereNotNull("thanked_at").Count(ctx)
	if err != nil {
		return err
	}
	latest, err := model.Query[models.Entry]().Latest("id").First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return err
	}

	c.Linef("Entries: %d", total)
	c.Linef("Thanked: %d", thanked)
	c.Linef("Latest:  %s", cmp.Or(latest.Name, "none"))
	c.Linef("Runtime: Laravel for Go %s (%s)", laravel.Version, runtime.Version())

	return nil
}
