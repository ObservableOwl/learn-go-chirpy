package main

import "net/http"

func (cfg *apiConfig) reset(w http.ResponseWriter, r *http.Request) {
	// log.Printf("%s %s", r.Method, r.URL.Path)
	cfg.fileserverHits.Store(0)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Hits reset\n"))
}