package domain

import "context"

// ChatRequest adalah payload request dari client kita
type ChatRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

// ChatResponse adalah payload response yang kita kembalikan ke client
type ChatResponse struct {
	Response string `json:"response"`
}

// OllamaRequest adalah payload yang akan dikirim ke Ollama
type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

// OllamaResponse adalah payload response asli dari Ollama
type OllamaResponse struct {
	Model     string `json:"model"`
	CreatedAt string `json:"created_at"`
	Response  string `json:"response"`
	Done      bool   `json:"done"`
}

// LLMRepository adalah kontrak interface untuk layer Repository
type LLMRepository interface {
	Generate(ctx context.Context, req *OllamaRequest) (*OllamaResponse, error)
}

// LLMUsecase adalah kontrak interface untuk layer Usecase
type LLMUsecase interface {
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
}
