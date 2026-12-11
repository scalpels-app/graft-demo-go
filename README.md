# Graft demo: the Go app

Live at [graft-go.scalpels.app](https://graft-go.scalpels.app), where it serves the Graft for Go user's guide.

A [Laravel for Go](https://github.com/laravel/go-framework) app that serves a few routes, a job and a command of a separate Laravel PHP app, [graft-demo-php](https://github.com/scalpels-app/graft-demo-php), and hands it everything else, in one process. Visitors share one session and one login across both. Copy it to graft your own app: point `graft.lock` at your PHP repo and replace the handlers.

Every response has an `X-Served-By` header: `go`, `php`, `php-octane` (an Octane route) or `php-static`.

## The PHP app is pinned in graft.lock

```toml
repository = "https://github.com/scalpels-app/graft-demo-php"
branch     = "main"
commit     = "…"
```

`build.sh` checks that commit out in `.php-app` (gitignored), where people and agents can read it next to the Go code. Because the PHP commit is part of a Go commit, a rollback rolls back both apps.

- `./graft.sh update` locks the PHP branch's head; `./graft.sh update <ref>` a branch, tag or commit.
- `./graft.sh use ../shop` serves a local working copy instead, to try unmerged PHP work.
- The PHP repo's Graft workflow moves the lock on every push to its `main`.

## What Go serves

| Piece | Go | PHP original, marked `#[Ported]` |
| --- | --- | --- |
| `POST /guestbook`, `POST /login` | `routes/web.go`, `handlers/` | `GuestbookController@store`, `LoginController@store` |
| `/go/guestbook`, `/go/account` | Go pages reading the same session and data | none |
| `guestbook:stats` | `commands/` | `GuestbookStats` |
| `App\Jobs\ThankSigner` | `jobs/thank_signer.go` | `ThankSigner` |
| Schedule | `commands/schedule.go` runs Go's tasks, then PHP's `schedule:run`, which skips ported commands | `routes/console.php`, unchanged |
| Octane | `GET /guestbook` and `GET /runtime` opted in, in `routes/php.go` | needs only `laravel/octane` installed |

To take over another piece: write it in Go, mark the PHP code `#[Ported]` in the PHP repo, and run `./app graft:check --accept` once the port matches.

## graft:check stops a release when the apps disagree

`./app graft:check` runs in CI and as the first deploy command. It fails when:

- a `#[Ported]` method or class changed in PHP since it was ported (the change would never run);
- Go serves a route, job or command that PHP doesn't mark `#[Ported]`, or the reverse;
- the apps read settings differently: `APP_KEY`, session driver, cookie, lifetime and serialization, cache store and prefix, queue connection, Redis prefix, or SQLite;
- the PHP app's packages need an extension the embedded PHP lacks.

`--accept` records the current `#[Ported]` code in `graft.lock`.

## Deploy to Laravel Cloud

Deploys go through CI, so `graft:check` runs before every release, including ones a PHP push starts.

| Setting | Value |
| --- | --- |
| Build command | `./cloud-build.sh` |
| Start command | `./app` |
| Deploy command | `./app graft:check && ./app artisan migrate --force` |
| Push to deploy | Off; turn on the deploy hook and store it as the `LARAVEL_CLOUD_DEPLOY_HOOK` secret in this repo |
| Resources | a Postgres or MySQL database, and a Valkey cache |
| Background processes | `./app queue:work` (Go's jobs) and `./app artisan queue:work` (PHP's) |
| Scheduler | On |
| Variables | `SESSION_DRIVER=redis`, `QUEUE_CONNECTION=redis`, `CACHE_STORE=redis`, `REDIS_CACHE_DB=0` |

Cloud's build token reads the PHP repo when it's in the same GitHub account. Otherwise store a fine-grained read token as the Cloud secret `GRAFT_GITHUB_TOKEN`.

## Run it locally

You need Go 1.27, PostgreSQL, Redis, and a php-embed build for your machine. Releases are Linux arm64 only; elsewhere build one with php-embed's `build.sh`.

```sh
PHP_EMBED_ARCHIVE=/path/to/php-embed-8.5.13-linux-x86_64.tar.gz ./build.sh
(cd .php-app && ../.php/bin/php ../.php/composer.phar install && cp .env.example .env)
cp .env.example .env      # same APP_KEY and database as .php-app/.env
./app artisan migrate --seed
PORT=8000 ./run.sh        # web server
./queue.sh                # Go queue worker
./schedule.sh             # scheduler, Go and PHP tasks
```
