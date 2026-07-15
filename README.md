# gator

`gator` is a command-line RSS feed aggregator written in Go. It lets multiple
local users follow RSS feeds, scrapes those feeds on a schedule, stores the
posts in a PostgreSQL database, and lets you browse them right from your
terminal.

## Prerequisites

You'll need two things installed to run `gator`:

- **Go** (1.23 or later) — https://go.dev/doc/install
- **PostgreSQL** (v15 or later) — https://www.postgresql.org/download/

Make sure your Postgres server is running and that you can connect to it. You'll
also want a database for gator to use (this README assumes one called `gator`).

## Installation

Install the `gator` CLI with `go install`:

```bash
go install github.com/DruidHellfire/gator@latest
```

This compiles a standalone `gator` binary into your `$GOBIN` (usually
`~/go/bin`). Make sure that directory is on your `PATH` so you can run `gator`
from anywhere.

## Configuration

`gator` reads a JSON config file from your home directory: `~/.gatorconfig.json`.
Create it with your database connection string:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable"
}
```

Replace `username` and `password` with your Postgres credentials. The
`?sslmode=disable` suffix is required for local development. The
`current_user_name` field is managed by gator itself — you don't need to add it.

## Database migrations

The database schema is managed with [goose](https://github.com/pressly/goose).
Clone this repo, then from the `sql/schema` directory run the migrations against
your database:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
cd sql/schema
goose postgres "postgres://username:password@localhost:5432/gator" up
```

## Usage

Register a user, add a feed, and start aggregating:

```bash
gator register lane                                  # create a user and log in
gator addfeed "Boot.dev Blog" "https://blog.boot.dev/index.xml"
gator agg 1m                                         # scrape followed feeds every minute
```

Leave `gator agg` running in one terminal while you use another to browse:

```bash
gator browse 5                                       # show the 5 most recent posts
```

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
