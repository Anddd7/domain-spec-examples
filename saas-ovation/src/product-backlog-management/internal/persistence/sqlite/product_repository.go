package sqlite

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"projectovation/product-backlog-management/internal/product"
)

type databaseFile struct {
	Products []productRecord `json:"products"`
}

type productRecord struct {
	ID          string `json:"id"`
	TenantID    string `json:"tenantId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
}

type Database struct {
	path string
	mu   sync.Mutex
}

type ProductRepository struct {
	database *Database
}

func OpenDatabase(dataSourceName string) (*Database, error) {
	if strings.TrimSpace(dataSourceName) == "" {
		return nil, errors.New("database path is required")
	}

	return &Database{path: dataSourceName}, nil
}

func NewProductRepository(database *Database) ProductRepository {
	return ProductRepository{database: database}
}

func (repository ProductRepository) InitSchema(ctx context.Context) error {
	_ = ctx
	_, err := repository.database.read()
	return err
}

func (repository ProductRepository) ExistsByTenantAndName(tenantID string, name string) (bool, error) {
	state, err := repository.database.read()
	if err != nil {
		return false, fmt.Errorf("query product by tenant and name: %w", err)
	}

	for _, record := range state.Products {
		if record.TenantID == tenantID && record.Name == name {
			return true, nil
		}
	}

	return false, nil
}

func (repository ProductRepository) Save(entity product.Product) error {
	repository.database.mu.Lock()
	defer repository.database.mu.Unlock()

	state, err := repository.database.readUnlocked()
	if err != nil {
		return fmt.Errorf("load database state: %w", err)
	}

	for _, record := range state.Products {
		if record.TenantID == entity.TenantID && record.Name == entity.Name {
			return product.ErrProductConflict
		}
	}

	state.Products = append(state.Products, productRecord{
		ID:          entity.ID,
		TenantID:    entity.TenantID,
		Name:        entity.Name,
		Description: entity.Description,
		CreatedAt:   entity.CreatedAt.Format(time.RFC3339Nano),
	})

	if err := repository.database.writeUnlocked(state); err != nil {
		return fmt.Errorf("insert product: %w", err)
	}

	return nil
}

func (repository ProductRepository) FindByID(productID string) (product.Product, error) {
	state, err := repository.database.read()
	if err != nil {
		return product.Product{}, fmt.Errorf("find product by id: %w", err)
	}

	for _, record := range state.Products {
		if record.ID != productID {
			continue
		}

		parsedCreatedAt, err := time.Parse(time.RFC3339Nano, record.CreatedAt)
		if err != nil {
			return product.Product{}, fmt.Errorf("parse product created_at: %w", err)
		}

		return product.Product{
			ID:          record.ID,
			TenantID:    record.TenantID,
			Name:        record.Name,
			Description: record.Description,
			CreatedAt:   parsedCreatedAt,
		}, nil
	}

	return product.Product{}, fmt.Errorf("find product by id: %w", os.ErrNotExist)
}

func (database *Database) read() (databaseFile, error) {
	database.mu.Lock()
	defer database.mu.Unlock()

	return database.readUnlocked()
}

func (database *Database) readUnlocked() (databaseFile, error) {
	if err := ensureParentDirectory(database.path); err != nil {
		return databaseFile{}, err
	}

	content, err := os.ReadFile(database.path)
	if errors.Is(err, os.ErrNotExist) {
		empty := databaseFile{Products: []productRecord{}}
		if err := database.writeUnlocked(empty); err != nil {
			return databaseFile{}, err
		}
		return empty, nil
	}
	if err != nil {
		return databaseFile{}, fmt.Errorf("read database file: %w", err)
	}

	state := databaseFile{}
	if len(content) == 0 {
		state.Products = []productRecord{}
		return state, nil
	}

	if err := json.Unmarshal(content, &state); err != nil {
		return databaseFile{}, fmt.Errorf("decode database file: %w", err)
	}
	if state.Products == nil {
		state.Products = []productRecord{}
	}

	return state, nil
}

func (database *Database) writeUnlocked(state databaseFile) error {
	content, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("encode database file: %w", err)
	}

	temporaryPath := database.path + ".tmp"
	if err := os.WriteFile(temporaryPath, content, 0o644); err != nil {
		return fmt.Errorf("write database temp file: %w", err)
	}

	if err := os.Rename(temporaryPath, database.path); err != nil {
		return fmt.Errorf("replace database file: %w", err)
	}

	return nil
}

func ensureParentDirectory(path string) error {
	parent := filepath.Dir(path)
	if parent == "." {
		return nil
	}

	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("create database directory: %w", err)
	}

	return nil
}
