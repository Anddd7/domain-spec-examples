package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"projectovation/product-backlog-management/internal/product"
)

func TestCreateProductPersistsProductInLocalDatabase(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "products.db")
	database, err := OpenDatabase(databasePath)
	if err != nil {
		t.Fatalf("OpenDatabase() error = %v", err)
	}

	repository := NewProductRepository(database)
	if err := repository.InitSchema(context.Background()); err != nil {
		t.Fatalf("InitSchema() error = %v", err)
	}

	entity := product.Product{
		ID:          "prd-001",
		TenantID:    "tenant-1",
		Name:        "Project Alpha",
		Description: "Initial product",
		CreatedAt:   time.Date(2026, 3, 16, 1, 0, 0, 0, time.UTC),
	}
	if err := repository.Save(entity); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	stored, err := repository.FindByID("prd-001")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	if stored.ID != entity.ID || stored.TenantID != entity.TenantID || stored.Name != entity.Name || stored.Description != entity.Description {
		t.Fatalf("stored product mismatch: got %#v", stored)
	}
}
