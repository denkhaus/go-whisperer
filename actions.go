package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"

	"go.uber.org/zap"
)

// recordAudio executes the sox command to record audio from the default device.
func recordAudio(soxPath string, logger *zap.Logger) error {
	logger.Info("Recording... Speak now. Recording will stop after a few seconds of silence.")
	cmd := exec.Command(soxPath, "-t", "waveaudio", "-d", "-r", "16000", "-c", "1", "-b", "16", audioFileName, "silence", "1", "0.1", "3%", "1", "2.0", "3%")

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to execute sox command: %w. Stderr: %s", err, stderr.String())
	}
	logger.Info("Recording finished.")
	return nil
}

// transcribe sends the audio file to the Groq API and returns the transcription.
func transcribe(apiKey, model, language string, logger *zap.Logger) (string, error) {
	file, err := os.Open(audioFileName)
	if err != nil {
		return "", fmt.Errorf("failed to open audio file: %w", err)
	}
	defer file.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", audioFileName)
	if err != nil {
		return "", fmt.Errorf("failed to create form file: %w", err)
	}
	if _, err := io.Copy(part, file); err != nil {
		return "", fmt.Errorf("failed to copy file to form: %w", err)
	}

	writer.WriteField("model", model)
	writer.WriteField("language", language)
	writer.Close()

	req, err := http.NewRequest("POST", groqAPIEndpoint, body)
	if err != nil {
		return "", fmt.Errorf("failed to create http request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request to Groq API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("groq API request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	var transcriptionResponse TranscriptionResponse
	if err := json.NewDecoder(resp.Body).Decode(&transcriptionResponse); err != nil {
		return "", fmt.Errorf("failed to decode api response: %w", err)
	}

	return transcriptionResponse.Text, nil
}
