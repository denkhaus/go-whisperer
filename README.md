# Go Whisperer

A simple, cross-platform speech-to-text tool that listens for a global hotkey, records audio from your microphone, transcribes it via the Groq API, and simulates keyboard input to type out the result.

## Features

- **Global Hotkey:** Trigger audio recording from anywhere in your OS.
- **Speech-to-Text:** Uses the fast Groq API with Whisper models for accurate transcription.
- **Keyboard Simulation:** Types the transcribed text directly into your active application.
- **Configurable:** Change the hotkey, model, and language via CLI flags.
- **Cross-Platform:** Works on Windows, macOS, and Linux (with dependencies installed).

## Prerequisites

This application requires **[SoX (Sound eXchange)](http://sox.sourceforge.net/)** for audio recording. Please ensure it is installed on your system and available in your system's PATH.

- **Windows:** `scoop install sox` or `choco install sox.portable`
- **macOS:** `brew install sox`
- **Linux:** `sudo apt-get install sox` or equivalent for your distribution.

## Installation

The easiest way to install Go Whisperer is to download the latest pre-built binary for your operating system from the [**GitHub Releases**](https://github.com/YOUR_USERNAME/YOUR_REPONAME/releases) page.

## Usage

After downloading, you can run the application from your terminal.

```bash
./go-whisperer --api-key YOUR_GROQ_API_KEY
```

The default hotkey to start recording is `ctrl+alt+s`.

### Command-Line Flags

| Flag        | Alias | Description                                                                 | Default            |
|-------------|-------|-----------------------------------------------------------------------------|--------------------|
| `--api-key` | `-k`  | Your Groq API key. Can also be set via `GROQ_API_KEY` env var.            | (required)         |
| `--hotkey`  | `-ht` | Hotkey to trigger recording.                                                | `ctrl+alt+s`       |
| `--model`   | `-m`  | The Whisper model to use for transcription.                                 | `whisper-large-v3` |
| `--language`| `-l`  | Language of the audio input (ISO 639-1 format).                             | `en`               |
| `--sox-path`|       | Path to the `sox` executable if it's not in your system's PATH.             | `sox`              |

## Development

To run the project from source, you'll need [Go](https://golang.org/) installed.

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/YOUR_USERNAME/YOUR_REPONAME.git
    cd go-whisperer
    ```

2.  **Run the application:**
    ```bash
    go run . --api-key YOUR_GROQ_API_KEY
    ```

3.  **Run tests:**
    The test suite is split to handle the CGo dependencies of the GUI automation library. To run the tests, use the `test_no_robotgo` build tag. This will test the core logic (API communication, etc.) without trying to compile the hotkey listener.
    ```bash
    go test -tags test_no_robotgo ./...
    ```

## Releasing

This project uses [GoReleaser](https://goreleaser.com/) to automate releases. The process is triggered by pushing a new Git tag.

1.  **Authenticate with the GitHub CLI:**
    ```bash
    gh auth login
    ```

2.  **Tag a new version and push:**
    ```bash
    git tag -a v0.3.0 -m "Release v0.3.0"
    git push origin main --tags
    ```

3.  **Run GoReleaser:**
    ```bash
    goreleaser release --clean
    ```
