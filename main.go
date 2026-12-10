package main

import (
	"log/slog"

	laravel "go.laravel.com"

	"github.com/scalpels-app/graft-go/php"

	"app/bootstrap"
)

func main() {
	phpApp, stop := php.Boot(slog.Default())
	defer stop()

	laravel.Run(bootstrap.Options(phpApp))
}
