package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
)

func (cfg *apiConfig) metricsHandler(w http.ResponseWriter, req *http.Request) {
	// template metrics page, fail if cannot template
	metricsTmpl := template.Must(template.ParseFiles("templates/metrics.html.tmpl"))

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