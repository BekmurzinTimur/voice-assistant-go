package main

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/ebitengine/oto/v3"
)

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

func play(audio []byte, audioCtx *oto.Context, startTime time.Time) error {

	speechStart := time.Since(startTime)
	fmt.Println("speechStart:", speechStart)
	if len(audio) < 44 {
		return errors.New("audio file generation error")
	}
	audioBody := audio[44:]

	player := audioCtx.NewPlayer(bytes.NewReader(audioBody))
	player.Play()
	for player.IsPlaying() {
		time.Sleep(10 * time.Millisecond)
	}
	return player.Err()
}
