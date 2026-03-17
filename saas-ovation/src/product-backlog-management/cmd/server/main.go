package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"projectovation/product-backlog-management/internal/api"
	"projectovation/product-backlog-management/internal/backlog"
	"projectovation/product-backlog-management/internal/persistence/sqlite"
	"projectovation/product-backlog-management/internal/product"
)

func main() {
	port := envOrDefault("PORT", "8080")
	databasePath := envOrDefault("DATABASE_PATH", "project-ovation.db")

	database, err := sqlite.OpenDatabase(databasePath)
	if err != nil {
		log.Fatal(err)
	}

	repository := sqlite.NewProductRepository(database)
	if err := repository.InitSchema(context.Background()); err != nil {
		log.Fatal(err)
	}

	service := product.NewService(repository, time.Now, nil)
	backlogService := backlog.NewService(repository, time.Now, nil)
	handler := api.NewHandler(service, backlogService)
	mux := http.NewServeMux()
	handler.Register(mux)

	address := fmt.Sprintf(":%s", port)
	log.Printf("product-backlog-management listening on %s", address)
	if err := http.ListenAndServe(address, mux); err != nil {
		log.Fatal(err)
	}
}

func envOrDefault(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
