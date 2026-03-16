package product

import (
	"errors"
	"testing"
	"time"
)

type inMemoryRepository struct {
	byID   map[string]Product
	byName map[string]string
}

func newInMemoryRepository() *inMemoryRepository {
	return &inMemoryRepository{
		byID:   map[string]Product{},
		byName: map[string]string{},
	}
}

func (repository *inMemoryRepository) ExistsByTenantAndName(tenantID string, name string) (bool, error) {
	_, ok := repository.byName[tenantID+":"+name]
	return ok, nil
}

func (repository *inMemoryRepository) Save(entity Product) error {
	key := entity.TenantID + ":" + entity.Name
	if _, ok := repository.byName[key]; ok {
		return ErrProductConflict
	}

	repository.byName[key] = entity.ID
	repository.byID[entity.ID] = entity
	return nil
}

func (repository *inMemoryRepository) FindByID(productID string) (Product, error) {
	entity, ok := repository.byID[productID]
	if !ok {
		return Product{}, errors.New("not found")
	}

	return entity, nil
}

func TestCreateProductSuccessReturnsCreatedProduct(t *testing.T) {
	repository := newInMemoryRepository()
	now := func() time.Time { return time.Date(2026, 3, 16, 1, 0, 0, 0, time.UTC) }
	service := NewService(repository, now, func() (string, error) { return "prd-001", nil })

	entity, err := service.CreateProduct(CreateProductCommand{
		TenantID:    "tenant-1",
		Name:        "Project Alpha",
		Description: "Initial product",
	})
	if err != nil {
		t.Fatalf("CreateProduct() error = %v", err)
	}

	if entity.ID != "prd-001" {
		t.Fatalf("product ID mismatch: got %s", entity.ID)
	}
	if entity.TenantID != "tenant-1" {
		t.Fatalf("tenant mismatch: got %s", entity.TenantID)
	}
	if entity.Name != "Project Alpha" {
		t.Fatalf("name mismatch: got %s", entity.Name)
	}
	if entity.Description != "Initial product" {
		t.Fatalf("description mismatch: got %s", entity.Description)
	}
}

func TestCreateProductConflictRejectedWithoutDuplicateWrite(t *testing.T) {
	repository := newInMemoryRepository()
	service := NewService(repository, time.Now, func() (string, error) { return "prd-001", nil })

	_, err := service.CreateProduct(CreateProductCommand{
		TenantID:    "tenant-1",
		Name:        "Project Alpha",
		Description: "Initial product",
	})
	if err != nil {
		t.Fatalf("first CreateProduct() error = %v", err)
	}

	_, err = service.CreateProduct(CreateProductCommand{
		TenantID:    "tenant-1",
		Name:        "Project Alpha",
		Description: "Initial product",
	})
	if !errors.Is(err, ErrProductConflict) {
		t.Fatalf("second CreateProduct() error = %v, want conflict", err)
	}

	if len(repository.byID) != 1 {
		t.Fatalf("repository entries = %d, want 1", len(repository.byID))
	}
}

func TestCreateProductInvalidPayloadRejected(t *testing.T) {
	repository := newInMemoryRepository()
	service := NewService(repository, time.Now, func() (string, error) { return "prd-001", nil })

	_, err := service.CreateProduct(CreateProductCommand{
		TenantID:    "tenant-1",
		Name:        "",
		Description: "Initial product",
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("CreateProduct() error = %v, want invalid input", err)
	}

	if len(repository.byID) != 0 {
		t.Fatalf("repository entries = %d, want 0", len(repository.byID))
	}
}
