package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

type parameters struct {
	Body string `json:"body"`
}
type response struct {
	Valid bool `json:"valid"`
	CleanedBody string `json:"cleaned_body"`
}

func validateChirpsHandler(w http.ResponseWriter, r *http.Request) {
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

	// Remove profanity
	params.Body = removeProfanity(params.Body)

	respondWithJSON(w, http.StatusOK, response{Valid: true, CleanedBody: params.Body})
}

// Only matches exactly to string split by space
// Improvement would be to remove if contains profanity
func removeProfanity(s string) string {
	profaneWords := map[string]struct{}{
		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {},
	}
	
	words := strings.Split(s, " ")
	for i, word := range words {
		if _,ok := profaneWords[strings.ToLower(word)]; ok {
			words[i] = "****"
		}
	}
	return strings.Join(words, " ")
}