package main

import (
	"log"
	"net/http"
)

func main() {

	// Create http.ServeMux to route requests
	mux := http.NewServeMux()

	// Create http.Server struct
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Run the server; log.Fatal reports the error and exits if it stops
	log.Fatal(server.ListenAndServe())

}
