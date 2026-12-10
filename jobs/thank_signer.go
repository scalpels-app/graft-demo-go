package jobs

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ThankSigner is the Go port of Laravel Classic's App\Jobs\ThankSigner. It
// keeps that class's name and its property names, so it runs the jobs the
// PHP app still dispatches.
type ThankSigner struct {
	Entry models.Entry `json:"entry" queue:"model"`
}

func (ThankSigner) JobName() string { return `App\Jobs\ThankSigner` }

func (j ThankSigner) Handle(ctx context.Context) error {
	return model.Update(ctx, &j.Entry, db.Values{
		"thanked_at": time.Now().UTC().Truncate(time.Second),
		"thanked_by": "go",
	})
}
