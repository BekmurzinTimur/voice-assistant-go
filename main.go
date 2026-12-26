package main

import (
	"bufio"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func main() {
	requestBody := `{"model":"qwen3.5:9b","think":false,"messages":[{"role":"user","content":"Hello!"}]}`
	
	requestUrl := "http://localhost:11434/api/chat"
	resp, err := http.Post(requestUrl, "application/json", strings.NewReader(requestBody))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if resp.StatusCode != 200 {
		err := handleStatuses(resp)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}
	defer resp.Body.Close()
	reader := bufio.NewReader(resp.Body)
	err = parse(reader)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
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


func parse(reader *bufio.Reader) error {
	for {
		line, err := reader.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return err
		}
		var out LineResponse
		err = json.Unmarshal(line, &out)
		if err != nil {
			return err
		}
		if out.Done {
			fmt.Print("\n")
		}
		fmt.Print(out.Message.Content)
	}
}
