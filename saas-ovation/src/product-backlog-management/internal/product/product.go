package product

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidInput    = errors.New("invalid input")
	ErrProductConflict = errors.New("product conflict")
)

type Product struct {
	ID          string
	TenantID    string
	Name        string
	Description string
	CreatedAt   time.Time
}

type CreateProductCommand struct {
	TenantID    string
	Name        string
	Description string
}

type Repository interface {
	ExistsByTenantAndName(tenantID string, name string) (bool, error)
	Save(product Product) error
	FindByID(productID string) (Product, error)
}

func (command CreateProductCommand) Validate() error {
	if strings.TrimSpace(command.TenantID) == "" {
		return ErrInvalidInput
	}

	if strings.TrimSpace(command.Name) == "" {
		return ErrInvalidInput
	}

	if strings.TrimSpace(command.Description) == "" {
		return ErrInvalidInput
	}

	return nil
}
