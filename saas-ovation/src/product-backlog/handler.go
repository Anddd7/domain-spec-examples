package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

var idCounter atomic.Uint64

var fibonacciPoints = map[int]struct{}{
	1: {}, 2: {}, 3: {}, 5: {}, 8: {}, 13: {}, 20: {},
}

type Handler struct {
	repo  *BacklogRepository
	authz Authorizer
}

func NewHandler(repo *BacklogRepository, authz Authorizer) *Handler {
	return &Handler{repo: repo, authz: authz}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /products", h.createProduct)
	mux.HandleFunc("POST /products/", h.productsSubroutes)
	return mux
}

func (h *Handler) createProduct(w http.ResponseWriter, r *http.Request) {
	type reqBody struct {
		TenantID    string `json:"tenantId"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	var req reqBody
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.TenantID == "" || req.Name == "" || req.Description == "" {
		writeError(w, http.StatusBadRequest, "invalid-request", "tenantId, name, description are required")
		return
	}

	p := Product{
		ProductID:   newID("prd"),
		TenantID:    req.TenantID,
		Name:        req.Name,
		Description: req.Description,
	}
	if err := h.repo.PutProduct(p); err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to save product")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *Handler) productsSubroutes(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/products/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		writeError(w, http.StatusNotFound, "route-not-found", "unknown route")
		return
	}

	productID := parts[0]
	if productID == "" {
		writeError(w, http.StatusNotFound, "route-not-found", "unknown route")
		return
	}

	switch {
	case len(parts) == 2 && parts[1] == "backlog-items":
		h.addBacklogItem(w, r, productID)
	case len(parts) == 2 && parts[1] == "sprints":
		h.createSprint(w, r, productID)
	case len(parts) == 6 && parts[1] == "sprints" && parts[3] == "backlog-items" && parts[5] == "schedule":
		h.scheduleBacklogItem(w, r, productID, parts[2], parts[4])
	case len(parts) == 6 && parts[1] == "sprints" && parts[3] == "backlog-items" && parts[5] == "commit":
		h.commitBacklogItem(w, r, productID, parts[2], parts[4])
	case len(parts) == 6 && parts[1] == "sprints" && parts[3] == "backlog-items" && parts[5] == "done":
		h.markBacklogItemDone(w, r, productID, parts[2], parts[4])
	default:
		writeError(w, http.StatusNotFound, "route-not-found", "unknown route")
	}
}

func (h *Handler) addBacklogItem(w http.ResponseWriter, r *http.Request, productID string) {
	type reqBody struct {
		TenantID    string `json:"tenantId"`
		Summary     string `json:"summary"`
		StoryPoints int    `json:"storyPoints"`
		Priority    string `json:"priority"`
	}
	var req reqBody
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.TenantID == "" || req.Summary == "" || req.Priority == "" {
		writeError(w, http.StatusBadRequest, "invalid-request", "tenantId, summary, priority are required")
		return
	}
	if _, ok := fibonacciPoints[req.StoryPoints]; !ok {
		writeError(w, http.StatusBadRequest, "invalid-request", "storyPoints must be Fibonacci")
		return
	}

	product, ok, err := h.repo.GetProduct(productID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to load product")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "product-not-found", "product not found")
		return
	}
	if product.TenantID != req.TenantID {
		writeError(w, http.StatusForbidden, "forbidden", "tenant mismatch")
		return
	}

	item := BacklogItem{
		BacklogItemID: newID("bli"),
		ProductID:     productID,
		Summary:       req.Summary,
		StoryPoints:   req.StoryPoints,
		Priority:      req.Priority,
		State:         "Planned",
	}
	if err := h.repo.PutItem(item); err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to save item")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) createSprint(w http.ResponseWriter, r *http.Request, productID string) {
	type reqBody struct {
		TenantID  string `json:"tenantId"`
		Name      string `json:"name"`
		Goal      string `json:"goal"`
		StartDate string `json:"startDate"`
		EndDate   string `json:"endDate"`
	}
	var req reqBody
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.TenantID == "" || req.Name == "" || req.Goal == "" || req.StartDate == "" || req.EndDate == "" {
		writeError(w, http.StatusBadRequest, "invalid-request", "tenantId, name, goal, startDate, endDate are required")
		return
	}

	product, ok, err := h.repo.GetProduct(productID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to load product")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "product-not-found", "product not found")
		return
	}
	if product.TenantID != req.TenantID {
		writeError(w, http.StatusForbidden, "forbidden", "tenant mismatch")
		return
	}

	startAt, err := parseDate(req.StartDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid-request", "invalid startDate")
		return
	}
	endAt, err := parseDate(req.EndDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid-request", "invalid endDate")
		return
	}
	if !endAt.After(startAt) {
		writeError(w, http.StatusBadRequest, "invalid-request", "endDate must be after startDate")
		return
	}

	sprint := Sprint{
		SprintID:  newID("spr"),
		ProductID: productID,
		Name:      req.Name,
		Goal:      req.Goal,
		StartDate: startAt,
		EndDate:   endAt,
	}
	if err := h.repo.PutSprint(sprint); err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to save sprint")
		return
	}
	writeJSON(w, http.StatusOK, sprint)
}

func (h *Handler) scheduleBacklogItem(w http.ResponseWriter, r *http.Request, productID, sprintID, itemID string) {
	if !h.verifyProtectedAction(w, r, "schedule") {
		return
	}

	item, sprint, ok := h.loadEntitiesForTransition(w, itemID, sprintID)
	if !ok {
		return
	}
	if item.ProductID != sprint.ProductID || sprint.ProductID != productID {
		writeError(w, http.StatusBadRequest, "invalid-transition", "item and sprint must belong to same product")
		return
	}
	if item.State == "Scheduled" && item.SprintID != "" {
		writeError(w, http.StatusConflict, "already-scheduled", "item already scheduled")
		return
	}
	if item.State != "Planned" {
		writeError(w, http.StatusBadRequest, "invalid-transition", "item must be Planned")
		return
	}

	item.State = "Scheduled"
	item.SprintID = sprint.SprintID
	if err := h.repo.PutItem(item); err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to save item")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"backlogItemId": item.BacklogItemID,
		"sprintId":      sprint.SprintID,
		"state":         item.State,
	})
}

func (h *Handler) commitBacklogItem(w http.ResponseWriter, r *http.Request, productID, sprintID, itemID string) {
	if !h.verifyProtectedAction(w, r, "commit") {
		return
	}

	item, sprint, ok := h.loadEntitiesForTransition(w, itemID, sprintID)
	if !ok {
		return
	}
	if item.ProductID != sprint.ProductID || sprint.ProductID != productID || item.SprintID != sprintID {
		writeError(w, http.StatusBadRequest, "invalid-transition", "item and sprint must belong to same product")
		return
	}
	if item.State != "Scheduled" {
		writeError(w, http.StatusBadRequest, "invalid-transition", "item must be Scheduled")
		return
	}

	item.State = "Committed"
	if err := h.repo.PutItem(item); err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to save item")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"backlogItemId": item.BacklogItemID,
		"sprintId":      sprint.SprintID,
		"state":         item.State,
	})
}

func (h *Handler) markBacklogItemDone(w http.ResponseWriter, r *http.Request, productID, sprintID, itemID string) {
	if !h.verifyProtectedAction(w, r, "done") {
		return
	}

	item, sprint, ok := h.loadEntitiesForTransition(w, itemID, sprintID)
	if !ok {
		return
	}
	if item.ProductID != sprint.ProductID || sprint.ProductID != productID || item.SprintID != sprintID {
		writeError(w, http.StatusBadRequest, "invalid-transition", "item and sprint must belong to same product")
		return
	}
	if item.State != "Committed" {
		writeError(w, http.StatusBadRequest, "invalid-transition", "item must be Committed")
		return
	}

	item.State = "Done"
	if err := h.repo.PutItem(item); err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to save item")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"backlogItemId": item.BacklogItemID,
		"sprintId":      sprint.SprintID,
		"state":         item.State,
	})
}

func (h *Handler) verifyProtectedAction(w http.ResponseWriter, r *http.Request, action string) bool {
	type reqBody struct {
		TenantID string `json:"tenantId"`
		ActorID  string `json:"actorId"`
	}
	var req reqBody
	if !decodeJSON(w, r, &req) {
		return false
	}
	if req.TenantID == "" || req.ActorID == "" {
		writeError(w, http.StatusBadRequest, "invalid-request", "tenantId and actorId are required")
		return false
	}

	result, err := h.authz.Verify(r.Context(), VerifyRequest{
		TenantID:     req.TenantID,
		ActorID:      req.ActorID,
		ResourceType: "backlog-item",
		Action:       action,
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, "upstream-unreachable", "unable to verify access")
		return false
	}
	if !result.Allowed {
		writeError(w, http.StatusForbidden, "forbidden", result.Reason)
		return false
	}
	return true
}

func (h *Handler) loadEntitiesForTransition(w http.ResponseWriter, itemID, sprintID string) (BacklogItem, Sprint, bool) {
	item, ok, err := h.repo.GetItem(itemID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to load item")
		return BacklogItem{}, Sprint{}, false
	}
	if !ok {
		writeError(w, http.StatusNotFound, "not-found", "backlog item not found")
		return BacklogItem{}, Sprint{}, false
	}

	sprint, ok, err := h.repo.GetSprint(sprintID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to load sprint")
		return BacklogItem{}, Sprint{}, false
	}
	if !ok {
		writeError(w, http.StatusNotFound, "not-found", "sprint not found")
		return BacklogItem{}, Sprint{}, false
	}

	return item, sprint, true
}

func parseDate(value string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t, nil
	}
	return time.Parse("2006-01-02", value)
}

func newID(prefix string) string {
	id := idCounter.Add(1)
	return fmt.Sprintf("%s-%d", prefix, id)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "invalid-request", "invalid json")
		return false
	}
	return true
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{
		"error":   code,
		"message": message,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
