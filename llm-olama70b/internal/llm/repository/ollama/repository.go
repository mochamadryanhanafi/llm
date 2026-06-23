package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"llm-api/internal/domain"
)

type repository struct {
	baseURL string
	client  *http.Client
}

// NewOllamaRepository menginisiasi objek Repository baru
func NewOllamaRepository(baseURL string, client *http.Client) domain.LLMRepository {
	return &repository{
		baseURL: baseURL,
		client:  client,
	}
}

func (r *repository) Generate(ctx context.Context, req *domain.OllamaRequest) (*domain.OllamaResponse, error) {
	url := fmt.Sprintf("%s/api/generate", r.baseURL)

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("gagal marshalling payload request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("gagal membuat request HTTP: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("gagal mengirim request ke Ollama: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("error dari Ollama API (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	var ollamaResp domain.OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return nil, errors.New("gagal mendekode response JSON dari Ollama")
	}

	return &ollamaResp, nil
}
