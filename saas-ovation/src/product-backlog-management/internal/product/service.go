package product

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

type Clock func() time.Time

type IDGenerator func() (string, error)

type Service struct {
	repository  Repository
	now         Clock
	generateID  IDGenerator
}

func NewService(repository Repository, now Clock, generateID IDGenerator) Service {
	if now == nil {
		now = time.Now
	}

	if generateID == nil {
		generateID = randomID
	}

	return Service{
		repository: repository,
		now:        now,
		generateID: generateID,
	}
}

func (service Service) CreateProduct(command CreateProductCommand) (Product, error) {
	if err := command.Validate(); err != nil {
		return Product{}, err
	}

	trimmedName := strings.TrimSpace(command.Name)
	conflict, err := service.repository.ExistsByTenantAndName(strings.TrimSpace(command.TenantID), trimmedName)
	if err != nil {
		return Product{}, fmt.Errorf("check product conflict: %w", err)
	}

	if conflict {
		return Product{}, ErrProductConflict
	}

	productID, err := service.generateID()
	if err != nil {
		return Product{}, fmt.Errorf("generate product id: %w", err)
	}

	product := Product{
		ID:          productID,
		TenantID:    strings.TrimSpace(command.TenantID),
		Name:        trimmedName,
		Description: strings.TrimSpace(command.Description),
		CreatedAt:   service.now().UTC(),
	}

	if err := service.repository.Save(product); err != nil {
		return Product{}, fmt.Errorf("save product: %w", err)
	}

	return product, nil
}

func randomID() (string, error) {
	raw := make([]byte, 8)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}

	return "prd-" + hex.EncodeToString(raw), nil
}
