package main

import (
	"log"
	"net/http"
)

func main() {

	// Create http.ServeMux to route requests
	mux := http.NewServeMux()
	mux.Handle(
		"/app/",
		http.StripPrefix("/app/", http.FileServer(http.Dir("./static/"))),
	)
	mux.Handle(
		"/app/assets/",
		http.StripPrefix("/app/assets/", http.FileServer(http.Dir("./assets/"))),
	)

	readinessHandler := func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK\n"))
	}
	mux.HandleFunc("/healthz", readinessHandler)

	
	// Create http.Server struct
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Run the server; log.Fatal reports the error and exits if it stops
	log.Fatal(server.ListenAndServe())

}
