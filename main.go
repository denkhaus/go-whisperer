package main

import (
	"os"

	"github.com/urfave/cli/v2"
	"go.uber.org/zap"
)

var (
	groqAPIEndpoint = "https://api.groq.com/openai/v1/audio/transcriptions"
)

const (
	audioFileName = "output.wav"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync() // flushes buffer, if any

	app := &cli.App{
		Name:  "go-whisperer",
		Usage: "A speech-to-text tool that outputs transcription via keyboard simulation.",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "api-key",
				Aliases: []string{"k"},
				Usage:   "Groq API key. Can also be set via GROQ_API_KEY environment variable.",
				EnvVars: []string{"GROQ_API_KEY"},
			},
			&cli.StringFlag{
				Name:    "hotkey",
				Aliases: []string{"ht"},
				Value:   "ctrl+alt+s",
				Usage:   "Hotkey to trigger recording (e.g., 'ctrl+alt+s').",
			},
			&cli.StringFlag{
				Name:    "model",
				Aliases: []string{"m"},
				Value:   "whisper-large-v3",
				Usage:   "The Whisper model to use for transcription.",
			},
			&cli.StringFlag{
				Name:    "language",
				Aliases: []string{"l"},
				Value:   "en",
				Usage:   "Language of the audio input (ISO 639-1 format).",
			},
			&cli.StringFlag{
				Name:  "sox-path",
				Value: "sox",
				Usage: "Path to the sox executable if not in PATH.",
			},
		},
		Action: func(c *cli.Context) error {
			return run(c, logger)
		},
	}

	if err := app.Run(os.Args); err != nil {
		logger.Fatal("Application failed", zap.Error(err))
	}
}