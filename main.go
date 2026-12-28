package main

import (
	"bytes"
	"html/template"
	"encoding/json"
	"log"
	"net/http"
	"sync/atomic"
)

// Create struct for stateful data
// cfg.fileserverHits 0    # atomic.Int32
type apiConfig struct {
	fileserverHits atomic.Int32
}

func respondWithError(w http.ResponseWriter, code int, msg string) {
	type errorResponse struct {
		Error string `json:"error"`
	}
	respondWithJSON(w, code, errorResponse{Error: msg})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	data, err := json.Marshal(payload)
	if err !=nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(data)
}

func validateChirpsHandler(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}
	type response struct {
		Valid bool `json:"valid"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
	}

	if len(params.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}

	respondWithJSON(w, http.StatusOK, response{Valid: true})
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
		_, _ = w.Write([]byte("OK\n"))
	}
	mux.HandleFunc("GET /healthz", readinessHandler)
	
	// template, fail if cannot template
	metricsTmpl := template.Must(template.ParseFiles("templates/metrics.html.tmpl"))

	// GET Metrics handler func
	metricsHandler := func(w http.ResponseWriter, req *http.Request) {
		data := struct {
			Hits int32
		}{
			Hits: cfg.fileserverHits.Load(),
		}

		// Render into a buffer first, so errors can still return a 500
		var buf bytes.Buffer
		if err := metricsTmpl.Execute(&buf, data); err != nil {
			log.Printf("rendering metrics :%v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
	}
	mux.HandleFunc("GET /admin/metrics", metricsHandler)

	// Metrics reset
	mux.HandleFunc("POST /admin/reset", cfg.reset)

	// # POST validate chirps handler function		
	mux.HandleFunc("POST /api/validate_chirp", validateChirpsHandler)

	
	// Create http.Server struct
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Run the server; log.Fatal reports the error and exits if it stops
	log.Fatal(server.ListenAndServe())

}
