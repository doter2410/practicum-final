package main

import (
	"go-final-project/pkg/db"
	"go-final-project/pkg/server"
	"log"
	"os"
)

func main() {

	logI := log.New(os.Stdout, "Server", log.LstdFlags)

	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}
	_, err := db.Init(dbFile)
	if err != nil {
		logI.Fatal(err)
	}

	srv := server.Router(logI)

	err = srv.HttpServer.ListenAndServe()
	if err != nil {
		logI.Fatal(err)
	}
}
