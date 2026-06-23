package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	llmHttp "llm-api/internal/llm/delivery/http"
	"llm-api/internal/llm/repository/ollama"
	"llm-api/internal/llm/usecase"
)

func main() {
	// === 1. Konfigurasi ===
	// Ambil Ollama URL dari environment variable, default ke localhost
	ollamaBaseURL := os.Getenv("OLLAMA_URL")
	if ollamaBaseURL == "" {
		ollamaBaseURL = "http://127.0.0.1:11434"
	}

	// === 2. Infrastruktur ===
	// Inisialisasi HTTP Client dengan timeout
	httpClient := &http.Client{
		Timeout: 120 * time.Second, // Timeout 2 menit karena proses inferensi LLM bisa memakan waktu
	}

	// === 3. Dependency Injection (Wiring) ===
	// Menghubungkan Repository -> Usecase -> Handler
	repo := ollama.NewOllamaRepository(ollamaBaseURL, httpClient)
	uc := usecase.NewLLMUsecase(repo)

	// === 4. Router Setup ===
	mux := http.NewServeMux()
	
	// Daftarkan API routes
	llmHttp.NewLLMHandler(mux, uc)

	// Daftarkan Static File Server untuk Frontend UI
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/", fs)

	// === 5. Start HTTP Server ===
	port := ":8080"
	fmt.Printf("Mulai menjalankan API server di http://localhost%s\n", port)
	
	// Server berjalan memblokir (blocking)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
