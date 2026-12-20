package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

// Create struct for stateful data
// cfg.fileserverHits 0    # atomic.Int32
type apiConfig struct {
	fileserverHits atomic.Int32
}

func (cfg *apiConfig) middlewareLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// log.Printf("%s %s", r.Method, r.URL.Path)
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w,r)
	})
}

func (cfg *apiConfig) reset(w http.ResponseWriter, r *http.Request) {
	// log.Printf("%s %s", r.Method, r.URL.Path)
	cfg.fileserverHits.Store(0)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Hits reset\n"))
}


func main() {
	cfg := &apiConfig{}

	// Create http.ServeMux to route requests
	mux := http.NewServeMux()
	
	appFiles := http.StripPrefix(
		"/app",
		http.FileServer(http.Dir("./static/")),
	)
	mux.Handle("/app/", cfg.middlewareLog(appFiles))

	assetFiles := http.StripPrefix(
		"/assets",
		http.FileServer(http.Dir("./assets/")),
	)
	mux.Handle("/assets/", cfg.middlewareLog(assetFiles))

	// GET Readiness handler func
	readinessHandler := func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK\n"))
	}
	mux.HandleFunc("/healthz", readinessHandler)

	// GET Metrics handler func
	metricsHandler := func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		body := fmt.Sprintf("Hits: %d", cfg.fileserverHits.Load())
		w.Write([]byte(body))
	}
	mux.HandleFunc("/metrics", metricsHandler)

	// Readiness reset
	mux.HandleFunc("/reset", cfg.reset)

	
	// Create http.Server struct
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Run the server; log.Fatal reports the error and exits if it stops
	log.Fatal(server.ListenAndServe())

}
