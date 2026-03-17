package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"projectovation/product-backlog-management/internal/backlog"
	"projectovation/product-backlog-management/internal/product"
)

type ProductCreator interface {
	CreateProduct(command product.CreateProductCommand) (product.Product, error)
}

type BacklogService interface {
	AddBacklogItem(command backlog.AddBacklogItemCommand) (backlog.BacklogItem, error)
	CreateSprint(command backlog.CreateSprintCommand) (backlog.Sprint, error)
	ScheduleBacklogItem(command backlog.ScheduleBacklogItemCommand) (backlog.BacklogItem, error)
	CommitBacklogItem(command backlog.CommitBacklogItemCommand) (backlog.BacklogItem, error)
	CompleteBacklogItem(command backlog.CompleteBacklogItemCommand) (backlog.BacklogItem, error)
}

type Handler struct {
	productService ProductCreator
	backlogService BacklogService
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

type addBacklogItemRequest struct {
	TenantID    string `json:"tenantId"`
	Summary     string `json:"summary"`
	StoryPoints int    `json:"storyPoints"`
	Priority    int    `json:"priority"`
}

type addBacklogItemResponse struct {
	BacklogItemID string `json:"backlogItemId"`
	ProductID     string `json:"productId"`
	Status        string `json:"status"`
}

type createSprintRequest struct {
	TenantID  string `json:"tenantId"`
	Name      string `json:"name"`
	Goal      string `json:"goal"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

type createSprintResponse struct {
	SprintID  string `json:"sprintId"`
	ProductID string `json:"productId"`
	Name      string `json:"name"`
}

type scheduleBacklogItemRequest struct {
	TenantID string `json:"tenantId"`
	SprintID string `json:"sprintId"`
}

type commitBacklogItemRequest struct {
	TenantID string `json:"tenantId"`
	MemberID string `json:"memberId"`
}

type completeBacklogItemRequest struct {
	TenantID string `json:"tenantId"`
	MemberID string `json:"memberId"`
}

type backlogItemStatusResponse struct {
	BacklogItemID string `json:"backlogItemId"`
	SprintID      string `json:"sprintId,omitempty"`
	Status        string `json:"status"`
}

func NewHandler(productService ProductCreator, backlogService BacklogService) Handler {
	return Handler{productService: productService, backlogService: backlogService}
}

func (handler Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /products", handler.handleCreateProduct)
	mux.HandleFunc("POST /products/{productId}/backlog-items", handler.handleAddBacklogItem)
	mux.HandleFunc("POST /products/{productId}/sprints", handler.handleCreateSprint)
	mux.HandleFunc("POST /products/{productId}/backlog-items/{backlogItemId}/schedule", handler.handleScheduleBacklogItem)
	mux.HandleFunc("POST /products/{productId}/sprints/{sprintId}/backlog-items/{backlogItemId}/commit", handler.handleCommitBacklogItem)
	mux.HandleFunc("POST /products/{productId}/backlog-items/{backlogItemId}/complete", handler.handleCompleteBacklogItem)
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

	entity, err := handler.productService.CreateProduct(product.CreateProductCommand{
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

func (handler Handler) handleAddBacklogItem(writer http.ResponseWriter, request *http.Request) {
	productID := strings.TrimSpace(request.PathValue("productId"))
	if productID == "" {
		writeError(writer, http.StatusBadRequest, "invalid_request", "productId is required")
		return
	}

	var payload addBacklogItemRequest
	if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request", "request body must be valid JSON")
		return
	}

	entity, err := handler.backlogService.AddBacklogItem(backlog.AddBacklogItemCommand{
		TenantID:    payload.TenantID,
		ProductID:   productID,
		Summary:     payload.Summary,
		StoryPoints: payload.StoryPoints,
		Priority:    payload.Priority,
	})
	if err != nil {
		switch {
		case errors.Is(err, backlog.ErrInvalidInput):
			writeError(writer, http.StatusBadRequest, "invalid_request", "tenantId, summary, storyPoints and priority are required")
		case errors.Is(err, backlog.ErrInvalidStoryPoint):
			writeError(writer, http.StatusUnprocessableEntity, "invalid_story_points", "storyPoints must be Fibonacci value")
		case errors.Is(err, backlog.ErrProductNotFound), errors.Is(err, os.ErrNotExist):
			writeError(writer, http.StatusNotFound, "product_not_found", "product not found")
		case errors.Is(err, backlog.ErrForbidden):
			writeError(writer, http.StatusForbidden, "forbidden", "tenant cannot access product")
		default:
			writeError(writer, http.StatusInternalServerError, "internal_error", "unexpected error")
		}
		return
	}

	writeJSON(writer, http.StatusCreated, addBacklogItemResponse{
		BacklogItemID: entity.ID,
		ProductID:     entity.ProductID,
		Status:        entity.Status,
	})
}

func (handler Handler) handleCreateSprint(writer http.ResponseWriter, request *http.Request) {
	productID := strings.TrimSpace(request.PathValue("productId"))
	if productID == "" {
		writeError(writer, http.StatusBadRequest, "invalid_request", "productId is required")
		return
	}

	var payload createSprintRequest
	if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request", "request body must be valid JSON")
		return
	}

	startDate, err := time.Parse(time.RFC3339, payload.StartDate)
	if err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request", "startDate must be RFC3339 datetime")
		return
	}
	endDate, err := time.Parse(time.RFC3339, payload.EndDate)
	if err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request", "endDate must be RFC3339 datetime")
		return
	}

	sprint, err := handler.backlogService.CreateSprint(backlog.CreateSprintCommand{
		TenantID:  payload.TenantID,
		ProductID: productID,
		Name:      payload.Name,
		Goal:      payload.Goal,
		StartDate: startDate,
		EndDate:   endDate,
	})
	if err != nil {
		switch {
		case errors.Is(err, backlog.ErrInvalidInput):
			writeError(writer, http.StatusBadRequest, "invalid_request", "tenantId, name and goal are required")
		case errors.Is(err, backlog.ErrRuleViolation):
			writeError(writer, http.StatusUnprocessableEntity, "invalid_sprint_dates", "endDate must be after startDate")
		case errors.Is(err, backlog.ErrProductNotFound), errors.Is(err, os.ErrNotExist):
			writeError(writer, http.StatusNotFound, "product_not_found", "product not found")
		case errors.Is(err, backlog.ErrForbidden):
			writeError(writer, http.StatusForbidden, "forbidden", "tenant cannot access product")
		default:
			writeError(writer, http.StatusInternalServerError, "internal_error", "unexpected error")
		}
		return
	}

	writeJSON(writer, http.StatusCreated, createSprintResponse{SprintID: sprint.ID, ProductID: sprint.ProductID, Name: sprint.Name})
}

func (handler Handler) handleScheduleBacklogItem(writer http.ResponseWriter, request *http.Request) {
	productID := strings.TrimSpace(request.PathValue("productId"))
	backlogItemID := strings.TrimSpace(request.PathValue("backlogItemId"))
	if productID == "" || backlogItemID == "" {
		writeError(writer, http.StatusBadRequest, "invalid_request", "productId and backlogItemId are required")
		return
	}

	var payload scheduleBacklogItemRequest
	if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request", "request body must be valid JSON")
		return
	}

	item, err := handler.backlogService.ScheduleBacklogItem(backlog.ScheduleBacklogItemCommand{
		TenantID:      payload.TenantID,
		ProductID:     productID,
		BacklogItemID: backlogItemID,
		SprintID:      payload.SprintID,
	})
	if err != nil {
		switch {
		case errors.Is(err, backlog.ErrInvalidInput):
			writeError(writer, http.StatusBadRequest, "invalid_request", "tenantId and sprintId are required")
		case errors.Is(err, backlog.ErrBacklogNotFound), errors.Is(err, backlog.ErrSprintNotFound), errors.Is(err, os.ErrNotExist):
			writeError(writer, http.StatusNotFound, "resource_not_found", "backlog item or sprint not found")
		case errors.Is(err, backlog.ErrConflict):
			writeError(writer, http.StatusConflict, "schedule_conflict", "backlog item already scheduled in another active sprint")
		case errors.Is(err, backlog.ErrRuleViolation):
			writeError(writer, http.StatusUnprocessableEntity, "rule_violation", "scheduling rule violated")
		case errors.Is(err, backlog.ErrForbidden):
			writeError(writer, http.StatusForbidden, "forbidden", "tenant cannot access target resource")
		default:
			writeError(writer, http.StatusInternalServerError, "internal_error", "unexpected error")
		}
		return
	}

	writeJSON(writer, http.StatusOK, backlogItemStatusResponse{BacklogItemID: item.ID, SprintID: item.SprintID, Status: item.Status})
}

func (handler Handler) handleCommitBacklogItem(writer http.ResponseWriter, request *http.Request) {
	productID := strings.TrimSpace(request.PathValue("productId"))
	sprintID := strings.TrimSpace(request.PathValue("sprintId"))
	backlogItemID := strings.TrimSpace(request.PathValue("backlogItemId"))
	if productID == "" || sprintID == "" || backlogItemID == "" {
		writeError(writer, http.StatusBadRequest, "invalid_request", "productId, sprintId and backlogItemId are required")
		return
	}

	var payload commitBacklogItemRequest
	if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request", "request body must be valid JSON")
		return
	}

	item, err := handler.backlogService.CommitBacklogItem(backlog.CommitBacklogItemCommand{
		TenantID:      payload.TenantID,
		ProductID:     productID,
		SprintID:      sprintID,
		BacklogItemID: backlogItemID,
		MemberID:      payload.MemberID,
	})
	if err != nil {
		switch {
		case errors.Is(err, backlog.ErrInvalidInput):
			writeError(writer, http.StatusBadRequest, "invalid_request", "tenantId and memberId are required")
		case errors.Is(err, backlog.ErrBacklogNotFound), errors.Is(err, os.ErrNotExist):
			writeError(writer, http.StatusNotFound, "resource_not_found", "backlog item not found")
		case errors.Is(err, backlog.ErrForbidden):
			writeError(writer, http.StatusForbidden, "forbidden", "member is not in tenant")
		case errors.Is(err, backlog.ErrRuleViolation):
			writeError(writer, http.StatusUnprocessableEntity, "rule_violation", "backlog item cannot be committed in current state")
		default:
			writeError(writer, http.StatusInternalServerError, "internal_error", "unexpected error")
		}
		return
	}

	writeJSON(writer, http.StatusOK, backlogItemStatusResponse{BacklogItemID: item.ID, SprintID: item.SprintID, Status: item.Status})
}

func (handler Handler) handleCompleteBacklogItem(writer http.ResponseWriter, request *http.Request) {
	productID := strings.TrimSpace(request.PathValue("productId"))
	backlogItemID := strings.TrimSpace(request.PathValue("backlogItemId"))
	if productID == "" || backlogItemID == "" {
		writeError(writer, http.StatusBadRequest, "invalid_request", "productId and backlogItemId are required")
		return
	}

	var payload completeBacklogItemRequest
	if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request", "request body must be valid JSON")
		return
	}

	item, err := handler.backlogService.CompleteBacklogItem(backlog.CompleteBacklogItemCommand{
		TenantID:      payload.TenantID,
		ProductID:     productID,
		BacklogItemID: backlogItemID,
		MemberID:      payload.MemberID,
	})
	if err != nil {
		switch {
		case errors.Is(err, backlog.ErrInvalidInput):
			writeError(writer, http.StatusBadRequest, "invalid_request", "tenantId and memberId are required")
		case errors.Is(err, backlog.ErrBacklogNotFound), errors.Is(err, os.ErrNotExist):
			writeError(writer, http.StatusNotFound, "resource_not_found", "backlog item not found")
		case errors.Is(err, backlog.ErrForbidden):
			writeError(writer, http.StatusForbidden, "forbidden", "member is not in tenant")
		case errors.Is(err, backlog.ErrRuleViolation):
			writeError(writer, http.StatusUnprocessableEntity, "rule_violation", "backlog item cannot be completed in current state")
		default:
			writeError(writer, http.StatusInternalServerError, "internal_error", "unexpected error")
		}
		return
	}

	writeJSON(writer, http.StatusOK, backlogItemStatusResponse{BacklogItemID: item.ID, Status: item.Status})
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
