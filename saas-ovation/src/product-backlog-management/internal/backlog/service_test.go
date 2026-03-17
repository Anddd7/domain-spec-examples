package backlog

import (
	"errors"
	"os"
	"testing"
	"time"
)

type inMemoryRepository struct {
	products map[string]ProductRef
	items    map[string]BacklogItem
	sprints  map[string]Sprint
}

func newInMemoryRepository() *inMemoryRepository {
	return &inMemoryRepository{
		products: map[string]ProductRef{},
		items:    map[string]BacklogItem{},
		sprints:  map[string]Sprint{},
	}
}

func (repository *inMemoryRepository) FindProductRef(productID string) (ProductRef, error) {
	ref, ok := repository.products[productID]
	if !ok {
		return ProductRef{}, os.ErrNotExist
	}
	return ref, nil
}

func (repository *inMemoryRepository) SaveBacklogItem(item BacklogItem) error {
	repository.items[item.ID] = item
	return nil
}

func (repository *inMemoryRepository) FindBacklogItem(backlogItemID string) (BacklogItem, error) {
	item, ok := repository.items[backlogItemID]
	if !ok {
		return BacklogItem{}, os.ErrNotExist
	}
	return item, nil
}

func (repository *inMemoryRepository) UpdateBacklogItem(item BacklogItem) error {
	if _, ok := repository.items[item.ID]; !ok {
		return os.ErrNotExist
	}
	repository.items[item.ID] = item
	return nil
}

func (repository *inMemoryRepository) SaveSprint(sprint Sprint) error {
	repository.sprints[sprint.ID] = sprint
	return nil
}

func (repository *inMemoryRepository) FindSprint(sprintID string) (Sprint, error) {
	sprint, ok := repository.sprints[sprintID]
	if !ok {
		return Sprint{}, os.ErrNotExist
	}
	return sprint, nil
}

func TestAddBacklogItemSuccessReturnsPlanned(t *testing.T) {
	repository := newInMemoryRepository()
	repository.products["prd-1"] = ProductRef{ID: "prd-1", TenantID: "tenant-1"}
	service := NewService(repository, func() time.Time { return time.Date(2026, 3, 16, 2, 0, 0, 0, time.UTC) }, func(prefix string) (string, error) {
		return prefix + "-001", nil
	})

	item, err := service.AddBacklogItem(AddBacklogItemCommand{TenantID: "tenant-1", ProductID: "prd-1", Summary: "setup repo", StoryPoints: 3, Priority: 1})
	if err != nil {
		t.Fatalf("AddBacklogItem() error = %v", err)
	}
	if item.Status != StatusPlanned {
		t.Fatalf("status = %s, want %s", item.Status, StatusPlanned)
	}
}

func TestAddBacklogItemInvalidStoryPointsRejected(t *testing.T) {
	repository := newInMemoryRepository()
	repository.products["prd-1"] = ProductRef{ID: "prd-1", TenantID: "tenant-1"}
	service := NewService(repository, time.Now, func(prefix string) (string, error) { return prefix + "-001", nil })

	_, err := service.AddBacklogItem(AddBacklogItemCommand{TenantID: "tenant-1", ProductID: "prd-1", Summary: "setup repo", StoryPoints: 4, Priority: 1})
	if !errors.Is(err, ErrInvalidStoryPoint) {
		t.Fatalf("AddBacklogItem() error = %v, want ErrInvalidStoryPoint", err)
	}
}

func TestCreateSprintInvalidDateRejected(t *testing.T) {
	repository := newInMemoryRepository()
	repository.products["prd-1"] = ProductRef{ID: "prd-1", TenantID: "tenant-1"}
	service := NewService(repository, time.Now, func(prefix string) (string, error) { return prefix + "-001", nil })

	_, err := service.CreateSprint(CreateSprintCommand{
		TenantID: "tenant-1",
		ProductID: "prd-1",
		Name: "Sprint 1",
		Goal: "ship",
		StartDate: time.Date(2026, 3, 20, 0, 0, 0, 0, time.UTC),
		EndDate: time.Date(2026, 3, 19, 0, 0, 0, 0, time.UTC),
	})
	if !errors.Is(err, ErrRuleViolation) {
		t.Fatalf("CreateSprint() error = %v, want ErrRuleViolation", err)
	}
}

func TestScheduleBacklogItemCrossProductRejected(t *testing.T) {
	repository := newInMemoryRepository()
	repository.items["bli-1"] = BacklogItem{ID: "bli-1", ProductID: "prd-1", TenantID: "tenant-1", Status: StatusPlanned}
	repository.sprints["spr-1"] = Sprint{ID: "spr-1", ProductID: "prd-2", TenantID: "tenant-1"}
	service := NewService(repository, time.Now, nil)

	_, err := service.ScheduleBacklogItem(ScheduleBacklogItemCommand{TenantID: "tenant-1", ProductID: "prd-1", BacklogItemID: "bli-1", SprintID: "spr-1"})
	if !errors.Is(err, ErrRuleViolation) {
		t.Fatalf("ScheduleBacklogItem() error = %v, want ErrRuleViolation", err)
	}
}

func TestCommitAndCompleteFlow(t *testing.T) {
	repository := newInMemoryRepository()
	repository.items["bli-1"] = BacklogItem{ID: "bli-1", ProductID: "prd-1", TenantID: "tenant-1", Status: StatusScheduled, SprintID: "spr-1"}
	service := NewService(repository, time.Now, nil)

	committed, err := service.CommitBacklogItem(CommitBacklogItemCommand{TenantID: "tenant-1", ProductID: "prd-1", SprintID: "spr-1", BacklogItemID: "bli-1", MemberID: "tenant-1:alice"})
	if err != nil {
		t.Fatalf("CommitBacklogItem() error = %v", err)
	}
	if committed.Status != StatusCommitted {
		t.Fatalf("status = %s, want %s", committed.Status, StatusCommitted)
	}

	done, err := service.CompleteBacklogItem(CompleteBacklogItemCommand{TenantID: "tenant-1", ProductID: "prd-1", BacklogItemID: "bli-1", MemberID: "tenant-1:bob"})
	if err != nil {
		t.Fatalf("CompleteBacklogItem() error = %v", err)
	}
	if done.Status != StatusDone {
		t.Fatalf("status = %s, want %s", done.Status, StatusDone)
	}
}
