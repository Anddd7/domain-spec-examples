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

	"projectovation/product-backlog-management/internal/backlog"
	"projectovation/product-backlog-management/internal/product"
)

type databaseFile struct {
	Products     []productRecord     `json:"products"`
	BacklogItems []backlogItemRecord `json:"backlogItems"`
	Sprints      []sprintRecord      `json:"sprints"`
}

type productRecord struct {
	ID          string `json:"id"`
	TenantID    string `json:"tenantId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
}

type backlogItemRecord struct {
	ID         string `json:"id"`
	ProductID  string `json:"productId"`
	TenantID   string `json:"tenantId"`
	Summary    string `json:"summary"`
	StoryPoints int   `json:"storyPoints"`
	Priority   int    `json:"priority"`
	Status     string `json:"status"`
	SprintID   string `json:"sprintId"`
	AssigneeID string `json:"assigneeId"`
	CreatedAt  string `json:"createdAt"`
	UpdatedAt  string `json:"updatedAt"`
}

type sprintRecord struct {
	ID        string `json:"id"`
	ProductID string `json:"productId"`
	TenantID  string `json:"tenantId"`
	Name      string `json:"name"`
	Goal      string `json:"goal"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	CreatedAt string `json:"createdAt"`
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

func (repository ProductRepository) FindProductRef(productID string) (backlog.ProductRef, error) {
	entity, err := repository.FindByID(productID)
	if err != nil {
		return backlog.ProductRef{}, err
	}

	return backlog.ProductRef{ID: entity.ID, TenantID: entity.TenantID}, nil
}

func (repository ProductRepository) SaveBacklogItem(item backlog.BacklogItem) error {
	repository.database.mu.Lock()
	defer repository.database.mu.Unlock()

	state, err := repository.database.readUnlocked()
	if err != nil {
		return fmt.Errorf("load database state: %w", err)
	}

	state.BacklogItems = append(state.BacklogItems, backlogItemRecord{
		ID:          item.ID,
		ProductID:   item.ProductID,
		TenantID:    item.TenantID,
		Summary:     item.Summary,
		StoryPoints: item.StoryPoints,
		Priority:    item.Priority,
		Status:      item.Status,
		SprintID:    item.SprintID,
		AssigneeID:  item.AssigneeID,
		CreatedAt:   item.CreatedAt.Format(time.RFC3339Nano),
		UpdatedAt:   item.UpdatedAt.Format(time.RFC3339Nano),
	})

	if err := repository.database.writeUnlocked(state); err != nil {
		return fmt.Errorf("save backlog item: %w", err)
	}

	return nil
}

func (repository ProductRepository) FindBacklogItem(backlogItemID string) (backlog.BacklogItem, error) {
	state, err := repository.database.read()
	if err != nil {
		return backlog.BacklogItem{}, fmt.Errorf("find backlog item: %w", err)
	}

	for _, record := range state.BacklogItems {
		if record.ID != backlogItemID {
			continue
		}

		createdAt, err := time.Parse(time.RFC3339Nano, record.CreatedAt)
		if err != nil {
			return backlog.BacklogItem{}, fmt.Errorf("parse backlog item created_at: %w", err)
		}
		updatedAt, err := time.Parse(time.RFC3339Nano, record.UpdatedAt)
		if err != nil {
			return backlog.BacklogItem{}, fmt.Errorf("parse backlog item updated_at: %w", err)
		}

		return backlog.BacklogItem{
			ID:          record.ID,
			ProductID:   record.ProductID,
			TenantID:    record.TenantID,
			Summary:     record.Summary,
			StoryPoints: record.StoryPoints,
			Priority:    record.Priority,
			Status:      record.Status,
			SprintID:    record.SprintID,
			AssigneeID:  record.AssigneeID,
			CreatedAt:   createdAt,
			UpdatedAt:   updatedAt,
		}, nil
	}

	return backlog.BacklogItem{}, fmt.Errorf("find backlog item: %w", os.ErrNotExist)
}

func (repository ProductRepository) UpdateBacklogItem(item backlog.BacklogItem) error {
	repository.database.mu.Lock()
	defer repository.database.mu.Unlock()

	state, err := repository.database.readUnlocked()
	if err != nil {
		return fmt.Errorf("load database state: %w", err)
	}

	index := -1
	for i, record := range state.BacklogItems {
		if record.ID == item.ID {
			index = i
			break
		}
	}
	if index == -1 {
		return fmt.Errorf("update backlog item: %w", os.ErrNotExist)
	}

	state.BacklogItems[index] = backlogItemRecord{
		ID:          item.ID,
		ProductID:   item.ProductID,
		TenantID:    item.TenantID,
		Summary:     item.Summary,
		StoryPoints: item.StoryPoints,
		Priority:    item.Priority,
		Status:      item.Status,
		SprintID:    item.SprintID,
		AssigneeID:  item.AssigneeID,
		CreatedAt:   item.CreatedAt.Format(time.RFC3339Nano),
		UpdatedAt:   item.UpdatedAt.Format(time.RFC3339Nano),
	}

	if err := repository.database.writeUnlocked(state); err != nil {
		return fmt.Errorf("update backlog item: %w", err)
	}

	return nil
}

func (repository ProductRepository) SaveSprint(sprint backlog.Sprint) error {
	repository.database.mu.Lock()
	defer repository.database.mu.Unlock()

	state, err := repository.database.readUnlocked()
	if err != nil {
		return fmt.Errorf("load database state: %w", err)
	}

	state.Sprints = append(state.Sprints, sprintRecord{
		ID:        sprint.ID,
		ProductID: sprint.ProductID,
		TenantID:  sprint.TenantID,
		Name:      sprint.Name,
		Goal:      sprint.Goal,
		StartDate: sprint.StartDate.Format(time.RFC3339Nano),
		EndDate:   sprint.EndDate.Format(time.RFC3339Nano),
		CreatedAt: sprint.CreatedAt.Format(time.RFC3339Nano),
	})

	if err := repository.database.writeUnlocked(state); err != nil {
		return fmt.Errorf("save sprint: %w", err)
	}

	return nil
}

func (repository ProductRepository) FindSprint(sprintID string) (backlog.Sprint, error) {
	state, err := repository.database.read()
	if err != nil {
		return backlog.Sprint{}, fmt.Errorf("find sprint: %w", err)
	}

	for _, record := range state.Sprints {
		if record.ID != sprintID {
			continue
		}

		startDate, err := time.Parse(time.RFC3339Nano, record.StartDate)
		if err != nil {
			return backlog.Sprint{}, fmt.Errorf("parse sprint startDate: %w", err)
		}
		endDate, err := time.Parse(time.RFC3339Nano, record.EndDate)
		if err != nil {
			return backlog.Sprint{}, fmt.Errorf("parse sprint endDate: %w", err)
		}
		createdAt, err := time.Parse(time.RFC3339Nano, record.CreatedAt)
		if err != nil {
			return backlog.Sprint{}, fmt.Errorf("parse sprint createdAt: %w", err)
		}

		return backlog.Sprint{
			ID:        record.ID,
			ProductID: record.ProductID,
			TenantID:  record.TenantID,
			Name:      record.Name,
			Goal:      record.Goal,
			StartDate: startDate,
			EndDate:   endDate,
			CreatedAt: createdAt,
		}, nil
	}

	return backlog.Sprint{}, fmt.Errorf("find sprint: %w", os.ErrNotExist)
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
		empty := databaseFile{Products: []productRecord{}, BacklogItems: []backlogItemRecord{}, Sprints: []sprintRecord{}}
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
		state.BacklogItems = []backlogItemRecord{}
		state.Sprints = []sprintRecord{}
		return state, nil
	}

	if err := json.Unmarshal(content, &state); err != nil {
		return databaseFile{}, fmt.Errorf("decode database file: %w", err)
	}
	if state.Products == nil {
		state.Products = []productRecord{}
	}
	if state.BacklogItems == nil {
		state.BacklogItems = []backlogItemRecord{}
	}
	if state.Sprints == nil {
		state.Sprints = []sprintRecord{}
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
