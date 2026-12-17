package main

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/Jamersal/internal/database"
	_ "github.com/lib/pq"

	"os"

	"github.com/Jamersal/internal/config"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {

	cfg, err := config.Read()

	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	dbURL := cfg.DBURL
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("error opening database: %v", err)
	}
	queries := database.New(db)

	fmt.Printf("Read config: %+v\n", cfg)
	s := &state{
		cfg: &cfg,
		db:  queries,
	}
	cmds := commands{
		handlers: make(map[string]func(*state, command) error),
	}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", handleraddFeed)
	if len(os.Args) < 2 {
		log.Fatal("need to provide a command")

	}
	cmd := command{
		name: os.Args[1],
		args: os.Args[2:],
	}
	err = cmds.run(s, cmd)
	if err != nil {
		log.Fatalf("error running command: %v", err)
	}

}
