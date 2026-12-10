package commands

import (
	"context"
	"os"
	"os/exec"

	laravel "go.laravel.com"
	"go.laravel.com/console"
)

// Artisan runs a Laravel Classic artisan command that hasn't moved to Go,
// as in `app artisan guestbook:thank`. main.go hands `app artisan …` to the
// embedded PHP before Laravel for Go starts, so this command exists so the
// scheduler can schedule artisan commands (`s.Command("artisan …")`, which
// runs each in a child process of the app) and so `app list` shows it.
type Artisan struct{}

func (*Artisan) Name() string        { return "artisan" }
func (*Artisan) Description() string { return "Run a Laravel Classic artisan command" }

func (*Artisan) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "COMMAND", Description: "The artisan command and its arguments", Many: true}}
}

// Run is reached only when the app calls the command in-process, as tests
// do, so it runs it the way main.go does: in a child process.
func (*Artisan) Run(ctx context.Context, c *console.Console) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, program, append([]string{"artisan"}, c.Args...)...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return &console.ExitError{Code: exit.ExitCode()}
		}
		return err
	}
	return nil
}
