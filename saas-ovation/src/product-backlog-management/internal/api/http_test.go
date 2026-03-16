package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"projectovation/product-backlog-management/internal/product"
)

type fakeProductService struct {
	create func(command product.CreateProductCommand) (product.Product, error)
}

func (service fakeProductService) CreateProduct(command product.CreateProductCommand) (product.Product, error) {
	return service.create(command)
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
	})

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
	})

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
	})

	mux := http.NewServeMux()
	handler.Register(mux)

	request := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(`{"tenantId":"tenant-1","name":"","description":"Initial product"}`))
	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

