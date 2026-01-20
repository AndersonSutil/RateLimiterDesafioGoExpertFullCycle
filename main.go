package main

import (
	"RateLimite_GoExpert/internal/limiter"
	"RateLimite_GoExpert/internal/middleware"
	"RateLimite_GoExpert/internal/storage"
	"RateLimite_GoExpert/pkg/config"
	"fmt"
	"log"
	"net/http"
)

func main() {
	cfg, err := config.LoadConfig(".")
	if err != nil {
		log.Fatalf("Erro ao carregar configurações: %v", err)
	}

	redisStorage := storage.NewRedisStorage(cfg.RedisHost, cfg.RedisPort, cfg.RedisPassword)
	rateLimiter := limiter.NewLimiter(redisStorage)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})

	// Injeta o middleware
	handler := middleware.RateLimiterMiddleware(rateLimiter, *cfg)(mux)

	fmt.Println("Servidor rodando na porta 8080...")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
