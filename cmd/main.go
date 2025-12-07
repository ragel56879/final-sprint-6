package main

import (
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
	"log"
	"os"
)

func main() {
	logger := log.New(os.Stdout, "logger: ", log.Ldate|log.Ltime|log.Lshortfile)
	server := server.NewServer(logger)

	err := server.HttpServer.ListenAndServe()
	if err != nil {
		logger.Fatal(err)
	}
}
