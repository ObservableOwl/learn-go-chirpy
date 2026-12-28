package main

import (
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


func main() {
	apiCfg := &apiConfig{}

	// Create http.ServeMux to route requests
	mux := http.NewServeMux()
	
	appFiles := http.StripPrefix(
		"/app",
		http.FileServer(http.Dir("./static/")),
	)
	mux.Handle("/app/", apiCfg.middlewareLog(appFiles))

	assetFiles := http.StripPrefix(
		"/assets",
		http.FileServer(http.Dir("./assets/")),
	)
	mux.Handle("/assets/", apiCfg.middlewareLog(assetFiles))

	mux.HandleFunc("GET /healthz", readinessHandler)
	
	// Metrics (GET)
	mux.HandleFunc("GET /admin/metrics", apiCfg.metricsHandler)

	// Metrics reset (POST)
	mux.HandleFunc("POST /admin/reset", apiCfg.reset)

	// Validate chirps handler function (POST)		
	mux.HandleFunc("POST /api/validate_chirp", validateChirpsHandler)

	
	// Create http.Server struct
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Run the server; log.Fatal reports the error and exits if it stops
	log.Fatal(server.ListenAndServe())

}
