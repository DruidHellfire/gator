package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/DruidHellfire/gator/internal/config"
	"github.com/DruidHellfire/gator/internal/database"

	_ "github.com/lib/pq" // registers the "postgres" driver for database/sql; imported for side effects only
)

func main() {
	// Read the config (which now holds the db_url connection string).
	cfg, err := config.Read()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading config: %v\n", err)
		os.Exit(1)
	}

	// Open a connection to Postgres using the URL from the config.
	// sql.Open doesn't actually dial the DB yet; it just prepares the pool.
	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error connecting to database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	// Wrap the raw connection in the sqlc-generated query layer, and stash
	// both it and the config in the shared application state.
	dbQueries := database.New(db)
	s := &state{
		db:  dbQueries,
		cfg: &cfg,
	}

	// Build the command registry and register every known command.
	cmds := &commands{
		handlers: make(map[string]func(*state, command) error),
	}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	// os.Args[0] is the program name; we need at least a command name after it.
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "error: not enough arguments (usage: gator <command> [args...])")
		os.Exit(1)
	}

	// Split argv into the command name and its arguments.
	cmd := command{
		name: os.Args[1],
		args: os.Args[2:],
	}

	// Run it, and treat any returned error as a fatal exit-1.
	if err := cmds.run(s, cmd); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
