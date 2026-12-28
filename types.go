package main

import "time"

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type RequestBody struct {
	Model    string    `json:"model"`
	Think    bool      `json:"think"`
	Messages []Message `json:"messages"`
}

type ErrorMessage struct {
	Error string `json:"error"`
}

type LineResponse struct {
	Message   Message   `json:"message"`
	CreatedAt time.Time `json:"created_at"`
	Done      bool      `json:"done"`
	Model     string    `json:"model"`
}

type TTSRequestBody struct {
	Text string `json:"text"`
}
