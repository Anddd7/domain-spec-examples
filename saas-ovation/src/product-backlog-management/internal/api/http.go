package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"projectovation/product-backlog-management/internal/product"
)

type ProductCreator interface {
	CreateProduct(command product.CreateProductCommand) (product.Product, error)
}

type Handler struct {
	service ProductCreator
}

type createProductRequest struct {
	TenantID    string `json:"tenantId"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type createProductResponse struct {
	ProductID   string `json:"productId"`
	TenantID    string `json:"tenantId"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func NewHandler(service ProductCreator) Handler {
	return Handler{service: service}
}

func (handler Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /products", handler.handleCreateProduct)
}

func (handler Handler) handleCreateProduct(writer http.ResponseWriter, request *http.Request) {
	var payload createProductRequest
	if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request", "request body must be valid JSON")
		return
	}

	if strings.TrimSpace(payload.TenantID) == "" || strings.TrimSpace(payload.Name) == "" || strings.TrimSpace(payload.Description) == "" {
		writeError(writer, http.StatusBadRequest, "invalid_request", "tenantId, name and description are required")
		return
	}

	entity, err := handler.service.CreateProduct(product.CreateProductCommand{
		TenantID:    payload.TenantID,
		Name:        payload.Name,
		Description: payload.Description,
	})
	if err != nil {
		switch {
		case errors.Is(err, product.ErrInvalidInput):
			writeError(writer, http.StatusBadRequest, "invalid_request", "tenantId, name and description are required")
		case errors.Is(err, product.ErrProductConflict):
			writeError(writer, http.StatusConflict, "product_conflict", "product already exists for tenant")
		default:
			writeError(writer, http.StatusInternalServerError, "internal_error", "unexpected error")
		}
		return
	}

	writeJSON(writer, http.StatusCreated, createProductResponse{
		ProductID:   entity.ID,
		TenantID:    entity.TenantID,
		Name:        entity.Name,
		Description: entity.Description,
	})
}

func writeJSON(writer http.ResponseWriter, statusCode int, payload any) {
	writer.Header().Set("content-type", "application/json")
	writer.WriteHeader(statusCode)
	_ = json.NewEncoder(writer).Encode(payload)
}

func writeError(writer http.ResponseWriter, statusCode int, code string, message string) {
	writeJSON(writer, statusCode, map[string]string{
		"error":   code,
		"message": message,
	})
}
