package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/chaaals/swanson/conf"
)

func main() {
	log.SetPrefix("[Swanson Microservice]: ")
	log.Printf("Setting up server...")

	conf, err := conf.LoadConfig()

	if err != nil {
		log.Fatalf("Failed to load config %v\n", err)
	} else {
		log.Printf("Environment variables loaded!")
	}

	mux := http.NewServeMux()

	server := &http.Server{
		Addr:    fmt.Sprintf("%v:%v", conf.ServerHost, conf.ServerPort),
		Handler: mux,
	}

	log.Printf("Starting server... Listening at http://%v", server.Addr)

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Something went wrong in starting the server %v\n", err)
	}
}
