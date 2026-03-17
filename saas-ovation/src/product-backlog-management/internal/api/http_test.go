package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"projectovation/product-backlog-management/internal/backlog"
	"projectovation/product-backlog-management/internal/product"
)

type fakeProductService struct {
	create func(command product.CreateProductCommand) (product.Product, error)
}

type fakeBacklogService struct {
	add      func(command backlog.AddBacklogItemCommand) (backlog.BacklogItem, error)
	create   func(command backlog.CreateSprintCommand) (backlog.Sprint, error)
	schedule func(command backlog.ScheduleBacklogItemCommand) (backlog.BacklogItem, error)
	commit   func(command backlog.CommitBacklogItemCommand) (backlog.BacklogItem, error)
	complete func(command backlog.CompleteBacklogItemCommand) (backlog.BacklogItem, error)
}

func (service fakeProductService) CreateProduct(command product.CreateProductCommand) (product.Product, error) {
	return service.create(command)
}

func (service fakeBacklogService) AddBacklogItem(command backlog.AddBacklogItemCommand) (backlog.BacklogItem, error) {
	if service.add == nil {
		return backlog.BacklogItem{}, errors.New("unexpected call")
	}

	return service.add(command)
}

func (service fakeBacklogService) CreateSprint(command backlog.CreateSprintCommand) (backlog.Sprint, error) {
	if service.create == nil {
		return backlog.Sprint{}, errors.New("unexpected call")
	}

	return service.create(command)
}

func (service fakeBacklogService) ScheduleBacklogItem(command backlog.ScheduleBacklogItemCommand) (backlog.BacklogItem, error) {
	if service.schedule == nil {
		return backlog.BacklogItem{}, errors.New("unexpected call")
	}

	return service.schedule(command)
}

func (service fakeBacklogService) CommitBacklogItem(command backlog.CommitBacklogItemCommand) (backlog.BacklogItem, error) {
	if service.commit == nil {
		return backlog.BacklogItem{}, errors.New("unexpected call")
	}

	return service.commit(command)
}

func (service fakeBacklogService) CompleteBacklogItem(command backlog.CompleteBacklogItemCommand) (backlog.BacklogItem, error) {
	if service.complete == nil {
		return backlog.BacklogItem{}, errors.New("unexpected call")
	}

	return service.complete(command)
}

func TestHandleCreateProductSuccess(t *testing.T) {
	handler := NewHandler(fakeProductService{
		create: func(command product.CreateProductCommand) (product.Product, error) {
			return product.Product{
				ID:          "prd-001",
				TenantID:    command.TenantID,
				Name:        command.Name,
				Description: command.Description,
			}, nil
		},
	}, fakeBacklogService{})

	mux := http.NewServeMux()
	handler.Register(mux)

	request := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(`{"tenantId":"tenant-1","name":"Project Alpha","description":"Initial product"}`))
	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusCreated)
	}

	var payload map[string]string
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if payload["productId"] != "prd-001" {
		t.Fatalf("productId = %s, want prd-001", payload["productId"])
	}
}

func TestHandleCreateProductConflict(t *testing.T) {
	handler := NewHandler(fakeProductService{
		create: func(command product.CreateProductCommand) (product.Product, error) {
			return product.Product{}, product.ErrProductConflict
		},
	}, fakeBacklogService{})

	mux := http.NewServeMux()
	handler.Register(mux)

	request := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(`{"tenantId":"tenant-1","name":"Project Alpha","description":"Initial product"}`))
	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	if response.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusConflict)
	}
}

func TestHandleCreateProductInvalidPayload(t *testing.T) {
	handler := NewHandler(fakeProductService{
		create: func(command product.CreateProductCommand) (product.Product, error) {
			return product.Product{}, errors.New("unexpected call")
		},
	}, fakeBacklogService{})

	mux := http.NewServeMux()
	handler.Register(mux)

	request := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(`{"tenantId":"tenant-1","name":"","description":"Initial product"}`))
	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestHandleAddBacklogItemSuccess(t *testing.T) {
	handler := NewHandler(fakeProductService{create: func(command product.CreateProductCommand) (product.Product, error) {
		return product.Product{}, errors.New("unexpected call")
	}}, fakeBacklogService{add: func(command backlog.AddBacklogItemCommand) (backlog.BacklogItem, error) {
		return backlog.BacklogItem{ID: "bli-1", ProductID: command.ProductID, Status: backlog.StatusPlanned}, nil
	}})

	mux := http.NewServeMux()
	handler.Register(mux)

	request := httptest.NewRequest(http.MethodPost, "/products/prd-1/backlog-items", bytes.NewBufferString(`{"tenantId":"tenant-1","summary":"setup repo","storyPoints":3,"priority":1}`))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusCreated)
	}
}

func TestHandleCreateSprintInvalidDateRejected(t *testing.T) {
	handler := NewHandler(fakeProductService{create: func(command product.CreateProductCommand) (product.Product, error) {
		return product.Product{}, errors.New("unexpected call")
	}}, fakeBacklogService{create: func(command backlog.CreateSprintCommand) (backlog.Sprint, error) {
		return backlog.Sprint{}, backlog.ErrRuleViolation
	}})

	mux := http.NewServeMux()
	handler.Register(mux)

	request := httptest.NewRequest(http.MethodPost, "/products/prd-1/sprints", bytes.NewBufferString(`{"tenantId":"tenant-1","name":"Sprint 1","goal":"ship","startDate":"2026-03-20T00:00:00Z","endDate":"2026-03-19T00:00:00Z"}`))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnprocessableEntity)
	}
}

func TestHandleCompleteBacklogItemSuccess(t *testing.T) {
	handler := NewHandler(fakeProductService{create: func(command product.CreateProductCommand) (product.Product, error) {
		return product.Product{}, errors.New("unexpected call")
	}}, fakeBacklogService{complete: func(command backlog.CompleteBacklogItemCommand) (backlog.BacklogItem, error) {
		return backlog.BacklogItem{ID: command.BacklogItemID, Status: backlog.StatusDone, UpdatedAt: time.Now()}, nil
	}})

	mux := http.NewServeMux()
	handler.Register(mux)

	request := httptest.NewRequest(http.MethodPost, "/products/prd-1/backlog-items/bli-1/complete", bytes.NewBufferString(`{"tenantId":"tenant-1","memberId":"tenant-1:alice"}`))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
}

