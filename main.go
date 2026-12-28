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
)

var systemPrompt = Message{
	Content: "You are a helpful dental assistant at Super Dental Clinic. We are based in NYC, Manhattan. We are open from 8:00 to 16:00. Current schedule is free. Our prices are 100$ for a new mouth, and 10k for a cranyoplastic surgery, 100$ for cleaning your existing mouth. Reply in one or two short sentences. Do not invent facts or hallucinate.",
	Role:    "system",
}

func main() {
	var scanner *bufio.Scanner
	scanner = bufio.NewScanner(os.Stdin)
	var history []Message = make([]Message, 0)
	history = append(history, systemPrompt)
	var err error = nil
	for {
		history, err = turn(history, scanner)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

}

func turn(history []Message, scanner *bufio.Scanner) ([]Message, error) {
	if scanner.Scan() {
		text := scanner.Text()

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
		reader := bufio.NewReader(resp.Body)
		response, err := parse(reader)
		history = append(history, response)
		if err != nil {
			return history, err
		}
		err = speak(response.Content)
		if err != nil {
			return history, err
		}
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

func parse(reader *bufio.Reader) (Message, error) {
	var out LineResponse
	var fullText string = ""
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
		fmt.Print(out.Message.Content)
		if out.Done {
			fmt.Print("\n")
			var message Message = Message{
				Role:    out.Message.Role,
				Content: fullText,
			}
			return message, nil

		}
	}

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
