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
	// Menentukan target model secara internal di sisi business logic
	// Kita set default menggunakan model yang ada pada docker VM: dolphin-llama3:70b
	ollamaReq := &domain.OllamaRequest{
		Model:  "dolphin-llama3:70b",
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
