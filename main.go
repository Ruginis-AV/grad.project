package main

import (
	"log"
	"os"

	"grad.project/pkg/db"
	"grad.project/pkg/server"
)

func main() {
	logger := log.New(os.Stdout, "", 0)

	schema, err := db.InitDB("./pkg/db/scheduler.db")
	if err != nil {
		logger.Fatal("faild to init db")
	}
	defer schema.Close()

	srv := server.New(logger, "localhost", 7540)

	srv.Start()
}
