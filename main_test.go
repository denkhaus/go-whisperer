package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"go.uber.org/zap"
)

func TestTranscribe(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	t.Run("Successful transcription", func(t *testing.T) {
		// Create a mock server
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/openai/v1/audio/transcriptions" {
				t.Fatalf("Expected to request ‘/openai/v1/audio/transcriptions’, got ‘%s’", r.URL.Path)
			}
			w.Header().Set("Content-Type", "application/json")
			response := TranscriptionResponse{Text: "Hello world"}
			if err := json.NewEncoder(w).Encode(response); err != nil {
				t.Fatal(err)
			}
		}))
		defer server.Close()

		// Override the global endpoint for this test
		originalEndpoint := groqAPIEndpoint
		groqAPIEndpoint = server.URL + "/openai/v1/audio/transcriptions"
		defer func() { groqAPIEndpoint = originalEndpoint }()

		// Create a dummy audio file
		dummyFile, err := os.Create(audioFileName)
		if err != nil {
			t.Fatal(err)
		}
		dummyFile.WriteString("dummy audio data")
		dummyFile.Close()
		defer os.Remove(audioFileName)

		// Call the function
		text, err := transcribe("fake-api-key", "test-model", "en", logger)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		if text != "Hello world" {
			t.Errorf("Expected text ‘Hello world’, got ‘%s’", text)
		}
	})

	t.Run("API error", func(t *testing.T) {
		// Create a mock server that returns an error
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer server.Close()

		// Override the global endpoint
		originalEndpoint := groqAPIEndpoint
		groqAPIEndpoint = server.URL
		defer func() { groqAPIEndpoint = originalEndpoint }()

		// Create a dummy audio file
		dummyFile, err := os.Create(audioFileName)
		if err != nil {
			t.Fatal(err)
		}
		dummyFile.Close()
		defer os.Remove(audioFileName)

		// Call the function
		_, err = transcribe("fake-api-key", "test-model", "en", logger)
		if err == nil {
			t.Fatal("Expected an error, but got none")
		}
	})
}
