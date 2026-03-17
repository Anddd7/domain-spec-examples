package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"projectovation/product-backlog-management/internal/backlog"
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

func TestPersistBacklogItemAndSprint(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "products.db")
	database, err := OpenDatabase(databasePath)
	if err != nil {
		t.Fatalf("OpenDatabase() error = %v", err)
	}

	repository := NewProductRepository(database)
	if err := repository.InitSchema(context.Background()); err != nil {
		t.Fatalf("InitSchema() error = %v", err)
	}

	productEntity := product.Product{
		ID:          "prd-001",
		TenantID:    "tenant-1",
		Name:        "Project Alpha",
		Description: "Initial product",
		CreatedAt:   time.Date(2026, 3, 16, 1, 0, 0, 0, time.UTC),
	}
	if err := repository.Save(productEntity); err != nil {
		t.Fatalf("Save(product) error = %v", err)
	}

	sprint := backlog.Sprint{
		ID:        "spr-001",
		ProductID: "prd-001",
		TenantID:  "tenant-1",
		Name:      "Sprint 1",
		Goal:      "ship",
		StartDate: time.Date(2026, 3, 20, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2026, 3, 27, 0, 0, 0, 0, time.UTC),
		CreatedAt: time.Date(2026, 3, 16, 1, 5, 0, 0, time.UTC),
	}
	if err := repository.SaveSprint(sprint); err != nil {
		t.Fatalf("SaveSprint() error = %v", err)
	}

	item := backlog.BacklogItem{
		ID:          "bli-001",
		ProductID:   "prd-001",
		TenantID:    "tenant-1",
		Summary:     "setup repo",
		StoryPoints: 3,
		Priority:    1,
		Status:      backlog.StatusPlanned,
		CreatedAt:   time.Date(2026, 3, 16, 1, 10, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2026, 3, 16, 1, 10, 0, 0, time.UTC),
	}
	if err := repository.SaveBacklogItem(item); err != nil {
		t.Fatalf("SaveBacklogItem() error = %v", err)
	}

	foundSprint, err := repository.FindSprint("spr-001")
	if err != nil {
		t.Fatalf("FindSprint() error = %v", err)
	}
	if foundSprint.ID != sprint.ID || foundSprint.ProductID != sprint.ProductID {
		t.Fatalf("found sprint mismatch: got %#v", foundSprint)
	}

	foundItem, err := repository.FindBacklogItem("bli-001")
	if err != nil {
		t.Fatalf("FindBacklogItem() error = %v", err)
	}
	if foundItem.ID != item.ID || foundItem.Status != backlog.StatusPlanned {
		t.Fatalf("found backlog item mismatch: got %#v", foundItem)
	}
}
