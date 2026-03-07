package main

import (
	"testing"
)

func TestURLShortener_Shorten(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"valid HTTP URL", "http://example.com", false},
		{"valid HTTPS URL", "https://google.com/search?q=test", false},
		{"invalid URL", "not-a-url", true},
		{"empty string", "", true},
	}

	shortener := NewURLShortener()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shortID, err := shortener.Shorten(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, expected error = %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(shortID) < 6 {
				t.Errorf("short ID too short: %s", shortID)
			}
		})
	}
}

func TestURLShortener_GetOriginal(t *testing.T) {
	shortener := NewURLShortener()
	shortID, _ := shortener.Shorten("http://example.com")

	tests := []struct {
		name          string
		id            string
		expectedError bool
	}{
		{"existing short ID", shortID, false},
		{"non-existing short ID", "unknown-id", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			originalURL, err := shortener.GetOriginal(tt.id)
			if (err != nil) != tt.expectedError {
				t.Errorf("error = %v, expected error = %v", err, tt.expectedError)
				return
			}
			if !tt.expectedError && originalURL != "http://example.com" {
				t.Errorf("expected original URL 'http://example.com', got '%s'", originalURL)
			}
		})
	}
}
