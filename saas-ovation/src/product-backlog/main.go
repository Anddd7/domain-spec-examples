package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	addr := envOrDefault("PORT", "8081")
	dbPath := envOrDefault("DB_PATH", "./data/product-backlog.db")
	verifyURL := envOrDefault("TAC_VERIFY_URL", "http://127.0.0.1:8082/tenant-access/verify")

	repo, err := NewBacklogRepository(dbPath)
	if err != nil {
		log.Fatalf("init repository: %v", err)
	}
	defer repo.Close()

	authz := NewAuthzClient(verifyURL)
	handler := NewHandler(repo, authz)
	log.Printf("product-backlog listening on :%s", addr)
	if err := http.ListenAndServe(":"+addr, handler.Routes()); err != nil {
		log.Fatalf("listen: %v", err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
