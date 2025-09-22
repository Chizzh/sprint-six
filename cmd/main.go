package main

import (

	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, `serv `, log.LstdFlags|log.Lshortfile)
	
	serv := server.New(logger)
	
	log.Println("Server has started")
	err := serv.ListenAndServe()
    if err != nil {
       logger.Fatalf("Server failed to start: %v", err)
    } 	
}