package main

// TranscriptionResponse matches the structure of the JSON response from the Groq API.
type TranscriptionResponse struct {
	Text string `json:"text"`
}
