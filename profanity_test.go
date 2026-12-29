package main

import "testing"

func TestRemoveProfanity(t *testing.T) {
	cases := []struct {
		name		string
		input		string
		expected	string
	}{
		{"no profanity", "I had a great breakfast", "I had a great breakfast"},
		{"single bad word", "what a kerfuffle today", "what a **** today"},
		{"uppercase", "Fornax is here", "**** is here"},
		{"punctuation ignored", "Sharbert! is fine", "Sharbert! is fine"},
		{"multiple words", "kerfuffle and SHARBERT", "**** and ****"},
		{"empty string", "", ""},
	}

	for _,c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := removeProfanity(c.input)
			if got != c.expected {
				t.Errorf("cleanedBody(%q) = %q, want %q", c.input, got, c.expected)
			}
		})
	}
}