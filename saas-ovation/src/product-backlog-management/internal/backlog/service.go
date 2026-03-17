package backlog

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Clock func() time.Time

type IDGenerator func(prefix string) (string, error)

type Service struct {
	repository Repository
	now        Clock
	generateID IDGenerator
}

func NewService(repository Repository, now Clock, generateID IDGenerator) Service {
	if now == nil {
		now = time.Now
	}
	if generateID == nil {
		generateID = randomID
	}

	return Service{repository: repository, now: now, generateID: generateID}
}

func (service Service) AddBacklogItem(command AddBacklogItemCommand) (BacklogItem, error) {
	if err := command.Validate(); err != nil {
		return BacklogItem{}, err
	}

	productRef, err := service.repository.FindProductRef(strings.TrimSpace(command.ProductID))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return BacklogItem{}, ErrProductNotFound
		}
		return BacklogItem{}, fmt.Errorf("find product: %w", err)
	}
	if productRef.TenantID != strings.TrimSpace(command.TenantID) {
		return BacklogItem{}, ErrForbidden
	}

	itemID, err := service.generateID("bli")
	if err != nil {
		return BacklogItem{}, fmt.Errorf("generate backlog item id: %w", err)
	}

	now := service.now().UTC()
	item := BacklogItem{
		ID:          itemID,
		ProductID:   productRef.ID,
		TenantID:    productRef.TenantID,
		Summary:     strings.TrimSpace(command.Summary),
		StoryPoints: command.StoryPoints,
		Priority:    command.Priority,
		Status:      StatusPlanned,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := service.repository.SaveBacklogItem(item); err != nil {
		return BacklogItem{}, fmt.Errorf("save backlog item: %w", err)
	}

	return item, nil
}

func (service Service) CreateSprint(command CreateSprintCommand) (Sprint, error) {
	if err := command.Validate(); err != nil {
		return Sprint{}, err
	}

	productRef, err := service.repository.FindProductRef(strings.TrimSpace(command.ProductID))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Sprint{}, ErrProductNotFound
		}
		return Sprint{}, fmt.Errorf("find product: %w", err)
	}
	if productRef.TenantID != strings.TrimSpace(command.TenantID) {
		return Sprint{}, ErrForbidden
	}

	sprintID, err := service.generateID("spr")
	if err != nil {
		return Sprint{}, fmt.Errorf("generate sprint id: %w", err)
	}

	sprint := Sprint{
		ID:        sprintID,
		ProductID: productRef.ID,
		TenantID:  productRef.TenantID,
		Name:      strings.TrimSpace(command.Name),
		Goal:      strings.TrimSpace(command.Goal),
		StartDate: command.StartDate.UTC(),
		EndDate:   command.EndDate.UTC(),
		CreatedAt: service.now().UTC(),
	}
	if err := service.repository.SaveSprint(sprint); err != nil {
		return Sprint{}, fmt.Errorf("save sprint: %w", err)
	}

	return sprint, nil
}

func (service Service) ScheduleBacklogItem(command ScheduleBacklogItemCommand) (BacklogItem, error) {
	if err := command.Validate(); err != nil {
		return BacklogItem{}, err
	}

	item, err := service.repository.FindBacklogItem(strings.TrimSpace(command.BacklogItemID))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return BacklogItem{}, ErrBacklogNotFound
		}
		return BacklogItem{}, fmt.Errorf("find backlog item: %w", err)
	}

	sprint, err := service.repository.FindSprint(strings.TrimSpace(command.SprintID))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return BacklogItem{}, ErrSprintNotFound
		}
		return BacklogItem{}, fmt.Errorf("find sprint: %w", err)
	}

	if item.TenantID != strings.TrimSpace(command.TenantID) || sprint.TenantID != strings.TrimSpace(command.TenantID) {
		return BacklogItem{}, ErrForbidden
	}
	if item.ProductID != strings.TrimSpace(command.ProductID) || sprint.ProductID != strings.TrimSpace(command.ProductID) {
		return BacklogItem{}, ErrRuleViolation
	}
	if item.SprintID != "" && item.SprintID != sprint.ID && (item.Status == StatusScheduled || item.Status == StatusCommitted) {
		return BacklogItem{}, ErrConflict
	}

	item.SprintID = sprint.ID
	item.Status = StatusScheduled
	item.UpdatedAt = service.now().UTC()

	if err := service.repository.UpdateBacklogItem(item); err != nil {
		return BacklogItem{}, fmt.Errorf("update backlog item: %w", err)
	}

	return item, nil
}

func (service Service) CommitBacklogItem(command CommitBacklogItemCommand) (BacklogItem, error) {
	if err := command.Validate(); err != nil {
		return BacklogItem{}, err
	}
	if !memberBelongsToTenant(command.MemberID, command.TenantID) {
		return BacklogItem{}, ErrForbidden
	}

	item, err := service.repository.FindBacklogItem(strings.TrimSpace(command.BacklogItemID))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return BacklogItem{}, ErrBacklogNotFound
		}
		return BacklogItem{}, fmt.Errorf("find backlog item: %w", err)
	}
	if item.TenantID != strings.TrimSpace(command.TenantID) || item.ProductID != strings.TrimSpace(command.ProductID) {
		return BacklogItem{}, ErrForbidden
	}
	if item.SprintID != strings.TrimSpace(command.SprintID) {
		return BacklogItem{}, ErrRuleViolation
	}
	if item.Status != StatusScheduled {
		return BacklogItem{}, ErrRuleViolation
	}

	item.Status = StatusCommitted
	item.AssigneeID = strings.TrimSpace(command.MemberID)
	item.UpdatedAt = service.now().UTC()

	if err := service.repository.UpdateBacklogItem(item); err != nil {
		return BacklogItem{}, fmt.Errorf("update backlog item: %w", err)
	}

	return item, nil
}

func (service Service) CompleteBacklogItem(command CompleteBacklogItemCommand) (BacklogItem, error) {
	if err := command.Validate(); err != nil {
		return BacklogItem{}, err
	}
	if !memberBelongsToTenant(command.MemberID, command.TenantID) {
		return BacklogItem{}, ErrForbidden
	}

	item, err := service.repository.FindBacklogItem(strings.TrimSpace(command.BacklogItemID))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return BacklogItem{}, ErrBacklogNotFound
		}
		return BacklogItem{}, fmt.Errorf("find backlog item: %w", err)
	}
	if item.TenantID != strings.TrimSpace(command.TenantID) || item.ProductID != strings.TrimSpace(command.ProductID) {
		return BacklogItem{}, ErrForbidden
	}
	if item.Status != StatusCommitted {
		return BacklogItem{}, ErrRuleViolation
	}

	item.Status = StatusDone
	item.UpdatedAt = service.now().UTC()

	if err := service.repository.UpdateBacklogItem(item); err != nil {
		return BacklogItem{}, fmt.Errorf("update backlog item: %w", err)
	}

	return item, nil
}

func randomID(prefix string) (string, error) {
	raw := make([]byte, 8)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}

	return prefix + "-" + hex.EncodeToString(raw), nil
}
