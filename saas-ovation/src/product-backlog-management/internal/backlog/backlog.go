package backlog

import (
	"errors"
	"strings"
	"time"
)

const (
	StatusPlanned   = "Planned"
	StatusScheduled = "Scheduled"
	StatusCommitted = "Committed"
	StatusDone      = "Done"
	StatusRemoved   = "Removed"
)

var (
	ErrInvalidInput      = errors.New("invalid input")
	ErrProductNotFound   = errors.New("product not found")
	ErrBacklogNotFound   = errors.New("backlog item not found")
	ErrSprintNotFound    = errors.New("sprint not found")
	ErrInvalidStoryPoint = errors.New("invalid story points")
	ErrRuleViolation     = errors.New("rule violation")
	ErrConflict          = errors.New("conflict")
	ErrForbidden         = errors.New("forbidden")
)

var allowedStoryPoints = map[int]struct{}{
	1:  {},
	2:  {},
	3:  {},
	5:  {},
	8:  {},
	13: {},
	20: {},
}

type ProductRef struct {
	ID       string
	TenantID string
}

type BacklogItem struct {
	ID           string
	ProductID    string
	TenantID     string
	Summary      string
	StoryPoints  int
	Priority     int
	Status       string
	SprintID     string
	AssigneeID   string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Sprint struct {
	ID        string
	ProductID string
	TenantID  string
	Name      string
	Goal      string
	StartDate time.Time
	EndDate   time.Time
	CreatedAt time.Time
}

type AddBacklogItemCommand struct {
	TenantID    string
	ProductID   string
	Summary     string
	StoryPoints int
	Priority    int
}

type CreateSprintCommand struct {
	TenantID   string
	ProductID  string
	Name       string
	Goal       string
	StartDate  time.Time
	EndDate    time.Time
}

type ScheduleBacklogItemCommand struct {
	TenantID      string
	ProductID     string
	BacklogItemID string
	SprintID      string
}

type CommitBacklogItemCommand struct {
	TenantID      string
	ProductID     string
	SprintID      string
	BacklogItemID string
	MemberID      string
}

type CompleteBacklogItemCommand struct {
	TenantID      string
	ProductID     string
	BacklogItemID string
	MemberID      string
}

type Repository interface {
	FindProductRef(productID string) (ProductRef, error)
	SaveBacklogItem(item BacklogItem) error
	FindBacklogItem(backlogItemID string) (BacklogItem, error)
	UpdateBacklogItem(item BacklogItem) error
	SaveSprint(sprint Sprint) error
	FindSprint(sprintID string) (Sprint, error)
}

func (command AddBacklogItemCommand) Validate() error {
	if strings.TrimSpace(command.TenantID) == "" || strings.TrimSpace(command.ProductID) == "" || strings.TrimSpace(command.Summary) == "" {
		return ErrInvalidInput
	}
	if command.Priority <= 0 {
		return ErrInvalidInput
	}
	if _, ok := allowedStoryPoints[command.StoryPoints]; !ok {
		return ErrInvalidStoryPoint
	}

	return nil
}

func (command CreateSprintCommand) Validate() error {
	if strings.TrimSpace(command.TenantID) == "" || strings.TrimSpace(command.ProductID) == "" || strings.TrimSpace(command.Name) == "" || strings.TrimSpace(command.Goal) == "" {
		return ErrInvalidInput
	}
	if !command.EndDate.After(command.StartDate) {
		return ErrRuleViolation
	}

	return nil
}

func (command ScheduleBacklogItemCommand) Validate() error {
	if strings.TrimSpace(command.TenantID) == "" || strings.TrimSpace(command.ProductID) == "" || strings.TrimSpace(command.BacklogItemID) == "" || strings.TrimSpace(command.SprintID) == "" {
		return ErrInvalidInput
	}

	return nil
}

func (command CommitBacklogItemCommand) Validate() error {
	if strings.TrimSpace(command.TenantID) == "" || strings.TrimSpace(command.ProductID) == "" || strings.TrimSpace(command.BacklogItemID) == "" || strings.TrimSpace(command.SprintID) == "" || strings.TrimSpace(command.MemberID) == "" {
		return ErrInvalidInput
	}

	return nil
}

func (command CompleteBacklogItemCommand) Validate() error {
	if strings.TrimSpace(command.TenantID) == "" || strings.TrimSpace(command.ProductID) == "" || strings.TrimSpace(command.BacklogItemID) == "" || strings.TrimSpace(command.MemberID) == "" {
		return ErrInvalidInput
	}

	return nil
}

func memberBelongsToTenant(memberID string, tenantID string) bool {
	return strings.HasPrefix(strings.TrimSpace(memberID), strings.TrimSpace(tenantID)+":")
}
