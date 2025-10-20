package main

import (
	"go_final_project/pkg/db"
	"go_final_project/pkg/server"
	"os"
)

func main() {

	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	if err := db.Init(dbFile); err != nil {
		panic(err)
	}
	defer db.Close()

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	if err := server.Start(port); err != nil {
		panic(err)
	}
}
