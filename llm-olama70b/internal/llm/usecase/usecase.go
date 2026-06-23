package usecase

import (
	"context"

	"llm-api/internal/domain"
)

type usecase struct {
	repo domain.LLMRepository
}

// NewLLMUsecase menginisiasi objek Usecase baru
func NewLLMUsecase(repo domain.LLMRepository) domain.LLMUsecase {
	return &usecase{
		repo: repo,
	}
}

func (u *usecase) Chat(ctx context.Context, req *domain.ChatRequest) (*domain.ChatResponse, error) {
	// Menentukan target model secara dinamis dari request
	targetModel := req.Model
	if targetModel == "" {
		targetModel = "dolphin-llama3:8b" // Default ke model yang cepat jika kosong
	}

	ollamaReq := &domain.OllamaRequest{
		Model:  targetModel,
		Prompt: req.Prompt,
		Stream: false,
	}

	// Panggil layer repository untuk menghubungi API
	ollamaResp, err := u.repo.Generate(ctx, ollamaReq)
	if err != nil {
		return nil, err
	}

	// Membungkus respons untuk dikirim kembali ke client
	return &domain.ChatResponse{
		Response: ollamaResp.Response,
	}, nil
}
