package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"go1f/pkg/db"
	"go1f/pkg/server"
	"go1f/tests"
)

func run() error {
	var port string
	var dbFile string

	if port = os.Getenv("TODO_PORT"); port == "" {
		port = strconv.Itoa(tests.Port)
	}

	if dbFile = os.Getenv("TODO_DBFILE"); dbFile == "" {
		dbFile = "scheduler.db"
	}

	store, err := db.Init(dbFile)
	if err != nil {
		return fmt.Errorf("init db: %w", err)
	}
	defer func() {
		_ = store.Close()
	}()

	return server.Run(port, store)
}

func main() {
	err := run()
	if err != nil {
		log.Fatal(err)
	}
}
