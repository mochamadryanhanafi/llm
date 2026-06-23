package http

import (
	"encoding/json"
	"log"
	"net/http"

	"llm-api/internal/domain"
)

// LLMHandler menangani HTTP request terkait LLM
type LLMHandler struct {
	usecase domain.LLMUsecase
}

// NewLLMHandler menginisialisasi router dan handler untuk LLM
func NewLLMHandler(mux *http.ServeMux, usecase domain.LLMUsecase) {
	handler := &LLMHandler{
		usecase: usecase,
	}

	// Mendaftarkan endpoint API
	mux.HandleFunc("/api/chat", handler.Chat)
}

// Chat adalah controller/handler yang menerima request POST /api/chat
func (h *LLMHandler) Chat(w http.ResponseWriter, r *http.Request) {
	// Hanya izinkan HTTP POST
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	// Decode request body menjadi struct ChatRequest
	var req domain.ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON request body"})
		return
	}
	
	// Validasi input
	if req.Prompt == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Prompt is required"})
		return
	}

	// Teruskan request ke layer Usecase
	resp, err := h.usecase.Chat(r.Context(), &req)
	if err != nil {
		log.Printf("[ERROR] Failed to process chat: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to process chat: " + err.Error()})
		return
	}

	// Kirimkan response kembali ke client
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
