# gator

`gator` is a command-line RSS feed aggregator written in Go. It lets multiple
local users follow RSS feeds, scrapes those feeds on a schedule, stores the
posts in a PostgreSQL database, and lets you browse them right from your
terminal.

## Motivation

Most RSS readers are heavyweight GUI apps or hosted web services. `gator` is
for people who live in the terminal and want their news there too — no browser,
no account on someone else's server, no tracking.

It's built around a few simple ideas:

- **Your feeds, your machine.** Everything lives in a local PostgreSQL database
  you control. Add feeds, follow the ones you care about, and read posts offline
  after they've been scraped.
- **Multi-user on a single box.** Like the shareware games of the early 2000s,
  several people can each keep their own set of followed feeds on one machine.
- **A long-running aggregator.** Leave `gator agg` running in the background and
  it continuously fetches the feeds you follow, always refreshing the
  least-recently-updated one first.

It also started life as a learning project for working with raw SQL in Go
(using [sqlc](https://sqlc.dev/) for type-safe queries and
[goose](https://github.com/pressly/goose) for migrations) — so the codebase is
a compact, readable example of that stack if you're studying it.

## Prerequisites

- **Go** (1.23 or later) — https://go.dev/doc/install
- **PostgreSQL** (v15 or later) — https://www.postgresql.org/download/

Make sure your Postgres server is running and that you can connect to it.

## Quick Start

1. **Install the CLI** with `go install`:

   ```bash
   go install github.com/DruidHellfire/gator@latest
   ```

   This builds a standalone `gator` binary into your `$GOBIN` (usually
   `~/go/bin`). Make sure that directory is on your `PATH`.

2. **Create a database** for gator to use:

   ```bash
   psql -U postgres -c "CREATE DATABASE gator;"
   ```

3. **Create the config file** at `~/.gatorconfig.json` with your connection
   string:

   ```json
   {
     "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable"
   }
   ```

   Replace `username` and `password` with your Postgres credentials. The
   `?sslmode=disable` suffix is required for local development. The
   `current_user_name` field is managed by gator — you don't need to add it.

4. **Run the database migrations.** The schema is managed with
   [goose](https://github.com/pressly/goose). Clone this repo to get the
   migration files, then apply them:

   ```bash
   go install github.com/pressly/goose/v3/cmd/goose@latest
   git clone https://github.com/DruidHellfire/gator.git
   cd gator/sql/schema
   goose postgres "postgres://username:password@localhost:5432/gator" up
   ```

5. **Register yourself and start reading:**

   ```bash
   gator register your-name
   gator addfeed "Boot.dev Blog" "https://blog.boot.dev/index.xml"
   gator agg 1m      # leave this running to scrape feeds every minute
   ```

   Then, in another terminal:

   ```bash
   gator browse 5    # show your 5 most recent posts
   ```

## Usage

A typical session looks like this:

```bash
gator register lane                                  # create a user and log in
gator addfeed "Boot.dev Blog" "https://blog.boot.dev/index.xml"
gator addfeed "Hacker News" "https://hnrss.org/newest"
gator following                                      # see what you follow
gator agg 1m                                         # start the aggregator (Ctrl+C to stop)
gator browse 10                                      # read the latest posts
```

`gator addfeed` automatically follows the feed you add. To read feeds someone
else on the machine already added, use `gator follow <url>` (find URLs with
`gator feeds`).

### Commands

| Command | Arguments | Description |
|---------|-----------|-------------|
| `register` | `<name>` | Create a new user and log in as them |
| `login` | `<name>` | Switch to an existing user |
| `users` | — | List all users (marks the current one) |
| `addfeed` | `<name> <url>` | Add a feed and follow it (logged-in) |
| `feeds` | — | List every feed and who added it |
| `follow` | `<url>` | Follow an existing feed (logged-in) |
| `following` | — | List the feeds you follow (logged-in) |
| `unfollow` | `<url>` | Unfollow a feed (logged-in) |
| `agg` | `<duration>` | Continuously scrape feeds, e.g. `1s`, `1m`, `1h` |
| `browse` | `[limit]` | Show recent posts from feeds you follow (default 2) |
| `reset` | — | Delete all users (and cascade) — for development |

Stop the `agg` loop at any time with `Ctrl+C`.

## Contributing

Contributions are welcome! To get set up for development:

1. **Fork and clone** the repo, then follow the [Quick Start](#quick-start) to
   get a working database and config.

2. **Install the code-generation tools.** The database layer is generated, not
   hand-written:

   ```bash
   go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
   go install github.com/pressly/goose/v3/cmd/goose@latest
   ```

3. **Understand the workflow** before you change anything database-related:

   - **Schema changes** go in `sql/schema/` as a new numbered goose migration
     (with both `-- +goose Up` and `-- +goose Down`). Apply it with `goose ... up`.
   - **Queries** go in `sql/queries/`. After editing schema *or* queries, run
     `sqlc generate` from the repo root to regenerate the Go code in
     `internal/database/`.
   - **Do not edit `internal/database/` by hand** — it's generated by `sqlc` and
     your changes will be overwritten. Change the SQL and regenerate instead.

4. **Build and test your changes:**

   ```bash
   go build ./...
   go vet ./...
   gofmt -l .        # should print nothing
   ```

   There are no automated tests yet — verifying a new command end-to-end against
   a local database (and adding tests) is a great first contribution.

5. **Open a pull request** describing what you changed and why. Keep commits
   focused and run `gofmt` before pushing.
