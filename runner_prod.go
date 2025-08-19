//go:build !test_no_robotgo

package main

import (
	"os"
	"os/exec"
	"strings"

	"github.com/go-vgo/robotgo"
	hook "github.com/robotn/gohook"
	"github.com/urfave/cli/v2"
	"go.uber.org/zap"
)

// run is the main action for the CLI application.
// It sets up the hotkey listener and blocks forever.
func run(c *cli.Context, logger *zap.Logger) error {
	apiKey := c.String("api-key")
	if apiKey == "" {
		return cli.Exit("Groq API key is required. Set it with --api-key or the GROQ_API_KEY environment variable.", 1)
	}

	soxPath := c.String("sox-path")
	soxAbsPath, err := exec.LookPath(soxPath)
	if err != nil {
		logger.Fatal("sox executable not found",
			zap.String("path_checked", soxPath),
			zap.Error(err),
			zap.String("suggestion", "Please install SoX or provide the correct path using --sox-path."),
		)
	}

	logger.Info("Found sox executable", zap.String("path", soxAbsPath))

	hotkey := c.String("hotkey")
	model := c.String("model")
	language := c.String("language")

	logger.Info("Go Whisperer is running...",
		zap.String("hotkey", hotkey),
		zap.String("model", model),
		zap.String("language", language),
	)

	mods, key := parseHotkey(hotkey)
	allKeys := append(mods, key)

	logger.Info("Registering hotkey", zap.Strings("keys", allKeys))

	hook.Register(hook.KeyDown, allKeys, func(e hook.Event) {
		logger.Info("Hotkey pressed, starting process")
		go handleSpeechToText(apiKey, model, language, soxAbsPath, logger)
	})

	s := hook.Start()
	<-hook.Process(s)
	return nil
}

// handleSpeechToText is the core logic function that gets triggered by the hotkey.
func handleSpeechToText(apiKey, model, language, soxPath string, logger *zap.Logger) {
	if err := recordAudio(soxPath, logger); err != nil {
		logger.Error("Error recording audio", zap.Error(err))
		return
	}

	defer os.Remove(audioFileName)

	logger.Info("Transcribing audio...")
	text, err := transcribe(apiKey, model, language, logger)
	if err != nil {
		logger.Error("Error transcribing audio", zap.Error(err))
		return
	}

	logger.Info("Transcription successful", zap.String("text", text))
	robotgo.TypeStr(text)
	logger.Info("Process finished.")
}

// parseHotkey parses a hotkey string (e.g., "ctrl+alt+s") into a slice of modifiers and the main key.
func parseHotkey(hotkey string) (mods []string, key string) {
	parts := strings.Split(hotkey, "+")
	if len(parts) == 0 {
		return nil, ""
	}

	// The last part is assumed to be the main key
	key = parts[len(parts)-1]

	// The rest are modifiers
	if len(parts) > 1 {
		mods = parts[:len(parts)-1]
	}

	return mods, key
}
