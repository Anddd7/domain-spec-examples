package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	addr := envOrDefault("PORT", "8082")
	dbPath := envOrDefault("DB_PATH", "./data/tenant-access.db")

	repo, err := NewMembershipRepository(dbPath)
	if err != nil {
		log.Fatalf("init repository: %v", err)
	}
	defer repo.Close()

	handler := NewHandler(repo)
	log.Printf("tenant-access listening on :%s", addr)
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
