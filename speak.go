package main

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"time"
)

func speak(text string, startTime time.Time) error {
	audio, err := synthesize(text)
	if err != nil {
		return err
	}
	return play(audio, startTime)
}

func synthesize(text string) ([]byte, error) {
	body, err := json.Marshal(TTSRequestBody{Text: text})
	if err != nil {
		return nil, err
	}

	resp, err := http.Post("http://localhost:5001/synthesize", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tts: unexpected status %s", resp.Status)
	}
	return io.ReadAll(resp.Body)
}

func play(audio []byte, startTime time.Time) error {
	path := "speech.wav"
	if err := os.WriteFile(path, audio, 0o644); err != nil {
		return err
	}

	speechStart := time.Since(startTime)
	fmt.Println("speechStart:", speechStart)
	return exec.Command("afplay", path).Run()
}
