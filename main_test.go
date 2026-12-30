package main

import "testing"

func TestGetEmdSymbolPos(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{"empty", "", ""},
		{"no ending yet", "It costs 100 dollars", ""},
		{"dot without a space yet", "It costs 100 dollars.", ""},
		{"dot", "It costs 100 dollars. Would", "It costs 100 dollars. "},
		{"question mark", "Is that okay? Yes", "Is that okay? "},
		{"exclamation mark", "Hello! How are you", "Hello! "},
		{"two symbols", "Really?! Yes", "Really?! "},
		{"decimal number", "It is 3.5 miles away", ""},
		{"same symbol twice", "One. Two. Three", "One. "},
		{"question before dot", "Is that okay? Yes. Good", "Is that okay? "},
		{"exclamation before question", "Hello! How are you? Good", "Hello! "},
		{"abbreviation", "Dr. Smith is in. Is that okay", "Dr. Smith is in. "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ""
			if pos := getEndSymbolPos(tt.text); pos > -1 {
				got = tt.text[:pos]
			}
			if got != tt.want {
				t.Errorf("text %q: got %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}
