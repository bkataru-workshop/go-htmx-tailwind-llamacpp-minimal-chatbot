package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"
)

const (
	llama_api_url = "http://localhost:8080"
	port          = ":8085"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type ChatResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
}

var conversationHistory []Message

func main() {
	http.HandleFunc("/", serveHome)
	http.HandleFunc("/chat", hancleChat)
	http.HandleFunc("/send", handleSend)

	log.Printf("Server starting on http://localhost%s", port)
	log.Fatal(http.ListenAndServe(port, http.HandlerFunc(withLogging)))
}

func withLogging(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s %s", r.Method, r.RequestURI)
	http.DefaultServeMux.ServeHTTP(w, r)
}

func serveHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	file := filepath.Join(".", "index.html")
	http.ServeFile(w, r, file)
}

func handleSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userMessage := r.FormValue("message")
	if userMessage == "" {
		http.Error(w, "Empty message", http.StatusBadRequest)
		return
	}

	// Add user message to history
	conversationHistory = append(conversationHistory, Message{
		Role:    "user",
		Content: userMessage,
	})

	// Call llama.cpp API
	aiMessage, err := getAIResponse(conversationHistory)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error: %v", err), http.StatusInternalServerError)
		return
	}

	// Add AI response to history
	conversationHistory = append(conversationHistory, Message{
		Role:    "assistant",
		Content: aiMessage,
	})

	// Return HTML for the new messages
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<div class="flex justify-end mb-4">
		<div class="bg-blue-500 text-white rounded-lg p-3 max-w-xs">
			%s
		</div>
	</div>
	<div class="flex justify-start mb-4">
		<div class="bg-gray-300 text-black rounded-lg p-3 max-w-xs">
			%s
		</div>
	</div>`, escapeHTML(userMessage), escapeHTML(aiMessage))
}

func hancleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// This endpoint could be used for future chat operations
	w.WriteHeader(http.StatusOK)
}

func getAIResponse(messages []Message) (string, error) {
	reqBody := ChatRequest{
		Model:    "Qwen_Qwen3-4B-Instruct-2507-IQ4_XS",
		Messages: messages,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest(
		"POST",
		llama_api_url+"/v1/chat/completions",
		bytes.NewBuffer(jsonBody),
	)
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Read the raw response body
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API error: %d - %s", resp.StatusCode, string(bodyBytes))
	}

	var chatResp ChatResponse
	if err := json.Unmarshal(bodyBytes, &chatResp); err != nil {
		return "", fmt.Errorf("decode error: %w", err)
	}

	fmt.Printf("parsed response successfully\n")

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("no response from API")
	}

	fmt.Printf("chatResp choices count: %d\n", len(chatResp.Choices))

	return chatResp.Choices[0].Message.Content, nil
}

func escapeHTML(s string) string {
	return fmt.Sprintf("%q", s)[1 : len(fmt.Sprintf("%q", s))-1]
}
