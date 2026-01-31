package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
)

type ChatRequest struct {
	Model    string `json:"model"`
	Messages []any  `json:"messages"`
}

func parseRequestBody(r *http.Request) (*ChatRequest, []byte, error) {
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, nil, err
	}
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	var chatReq ChatRequest
	if err := json.Unmarshal(bodyBytes, &chatReq); err != nil {
		return nil, nil, err
	}
	return &chatReq, bodyBytes, nil
}

func determineTarget(model string) string {
	if model == "gpt-4" || model == "gpt-3.5-turbo" {
		return "https://api.openai.com"
	} else if model == "claude-3" {
		return "https://api.anthropic.com"
	}
	// Fallback to local inference or default
	return "http://localhost:11434"
}

func handleProxy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST supported", http.StatusMethodNotAllowed)
		return
	}

	chatReq, _, err := parseRequestBody(r)
	if err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	targetURLStr := determineTarget(chatReq.Model)
	targetURL, err := url.Parse(targetURLStr)
	if err != nil {
		http.Error(w, "Invalid target URL", http.StatusInternalServerError)
		return
	}

	log.Printf("[Router] Routing model '%s' -> %s", chatReq.Model, targetURLStr)

	// In a real proxy, we would use httputil.NewSingleHostReverseProxy
	// For this mock, we just return a success message
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "success",
		"routed_to": targetURLStr,
		"model": chatReq.Model,
	})
}

func main() {
	http.HandleFunc("/v1/chat/completions", handleProxy)

	port := ":8080"
	log.Printf("[Router] Listening on port %s", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
