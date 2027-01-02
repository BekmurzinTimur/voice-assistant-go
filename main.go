package main

import (
	"bufio"
	"bytes"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/ebitengine/oto/v3"
)

func main() {
	audioCtx, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate:   22050,
		ChannelCount: 1,
		Format:       oto.FormatSignedInt16LE,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	<-ready
	if err := audioCtx.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var scanner *bufio.Scanner
	scanner = bufio.NewScanner(os.Stdin)
	var history []Message = make([]Message, 0)
	history = append(history, systemPrompt)
	for {
		history, err = turn(history, scanner, audioCtx)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

}

func turn(history []Message, scanner *bufio.Scanner, audioCtx *oto.Context) ([]Message, error) {
	if scanner.Scan() {
		startTime := time.Now()
		fmt.Println("StartTime:", startTime)
		text := scanner.Text()
		var wg sync.WaitGroup
		wg.Add(1)

		var message = Message{
			Role:    "user",
			Content: text,
		}
		history = append(history, message)
		resp, err := send(history)
		if err != nil {
			return []Message{}, err
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			err := handleStatuses(resp)
			if err != nil {
				return []Message{}, err
			}
		}
		firstResponse := time.Since(startTime)
		fmt.Println("firstResponse:", firstResponse)
		reader := bufio.NewReader(resp.Body)
		chText := make(chan string, 10)
		chAudio := make(chan []byte, 10)
		go func() {
			defer close(chAudio)
			for sentence := range chText {
				wav, err := synthesize(sentence)
				if err != nil {
					fmt.Println(err)
				} else {
					chAudio <- wav
				}
			}
		}()
		go func() {
			defer wg.Done()
			for audio := range chAudio {
				err := play(audio, audioCtx, startTime)
				if err != nil {
					fmt.Println(err)
				}
			}
		}()
		response, err := parse(reader, chText)
		fullResponse := time.Since(startTime)
		wg.Wait()
		history = append(history, response)
		if err != nil {
			return history, err
		}
		fmt.Println("fullResponse:", fullResponse)
		return history, nil
	} else {
		return []Message{}, errors.New("Coudn't read user prompt")
	}
}

func handleStatuses(resp *http.Response) error {
	var out ErrorMessage
	reader := bufio.NewReader(resp.Body)
	line, err := reader.ReadBytes('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	err = json.Unmarshal(line, &out)
	if err != nil {
		return err
	}
	return errors.New(out.Error)
}

func parse(reader *bufio.Reader, ch chan string) (Message, error) {
	defer close(ch)
	var out LineResponse
	var fullText string = ""
	var sentenceBuffer string = ""
	for {
		line, err := reader.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			return Message{}, err
		} else if err != nil {
			return Message{}, err
		}
		err = json.Unmarshal(line, &out)
		if err != nil {
			return Message{}, err
		}
		fullText += out.Message.Content
		sentenceBuffer += out.Message.Content
		sentence := ""
		endSymbolIndex := getEndSymbolPos(sentenceBuffer)
		if endSymbolIndex > -1 {
			sentence = sentenceBuffer[:endSymbolIndex]
			sentenceBuffer = sentenceBuffer[endSymbolIndex:]
			ch <- sentence
		}
		fmt.Print(sentence)
		if out.Done {
			if strings.TrimSpace(sentenceBuffer) != "" {
				ch <- sentenceBuffer
			}
			fmt.Print(sentenceBuffer)
			fmt.Print("\n")
			var message Message = Message{
				Role:    out.Message.Role,
				Content: fullText,
			}
			return message, nil

		}
	}

}

func getEndSymbolPos(text string) int {
	index := -1

	for i, char := range text {
		switch char {
		case '.':
			if strings.HasPrefix(text[i:], ". ") {
				possibleExcludeSymbol := strings.ToLower(text[:i+2])
				isExclude := strings.HasSuffix(possibleExcludeSymbol, "dr. ") || strings.HasSuffix(possibleExcludeSymbol, "mr. ") || strings.HasSuffix(possibleExcludeSymbol, "mrs. ")
				if isExclude {
					continue
				} else {
					return i + 2
				}
			}
		case '!':
			if strings.HasPrefix(text[i:], "! ") {
				return i + 2
			}

		case '?':
			if strings.HasPrefix(text[i:], "? ") {
				return i + 2
			}
		}
	}
	return index
}

func send(messages []Message) (*http.Response, error) {
	requestBody := RequestBody{
		Model:    "qwen3.5:9b",
		Think:    false,
		Messages: messages,
	}
	out, err := json.Marshal(requestBody)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	requestUrl := "http://localhost:11434/api/chat"
	return http.Post(requestUrl, "application/json", bytes.NewReader(out))

}
