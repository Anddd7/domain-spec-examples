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

const (
	taskStateNotStarted = "Not Started"
	taskStateInProgress = "In Progress"
	taskStateDone       = "Done"
)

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
	case len(parts) == 4 && parts[1] == "backlog-items" && parts[3] == "tasks":
		h.addTask(w, r, productID, parts[2])
	case len(parts) == 6 && parts[1] == "backlog-items" && parts[3] == "tasks" && parts[5] == "remaining-hours":
		h.updateTaskRemainingHours(w, r, productID, parts[2], parts[4])
	case len(parts) == 6 && parts[1] == "backlog-items" && parts[3] == "tasks" && parts[5] == "assign":
		h.assignTask(w, r, productID, parts[2], parts[4])
	case len(parts) == 6 && parts[1] == "backlog-items" && parts[3] == "tasks" && parts[5] == "start":
		h.startTask(w, r, productID, parts[2], parts[4])
	case len(parts) == 6 && parts[1] == "backlog-items" && parts[3] == "tasks" && parts[5] == "done":
		h.markTaskDone(w, r, productID, parts[2], parts[4])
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

func (h *Handler) addTask(w http.ResponseWriter, r *http.Request, productID, backlogItemID string) {
	type reqBody struct {
		TenantID       string `json:"tenantId"`
		ActorID        string `json:"actorId"`
		Name           string `json:"name"`
		Description    string `json:"description"`
		EstimatedHours int    `json:"estimatedHours"`
	}
	var req reqBody
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.TenantID == "" || req.ActorID == "" || req.Name == "" || req.Description == "" {
		writeError(w, http.StatusBadRequest, "invalid-request", "tenantId, actorId, name, description are required")
		return
	}
	if req.EstimatedHours < 0 {
		writeError(w, http.StatusBadRequest, "invalid-request", "estimatedHours cannot be negative")
		return
	}

	if !h.authorizeAction(w, r, req.TenantID, req.ActorID, "task-add") {
		return
	}

	if _, ok := h.loadBacklogItemForTaskOperation(w, productID, backlogItemID); !ok {
		return
	}

	task := Task{
		TaskID:         newID("tsk"),
		BacklogItemID:  backlogItemID,
		Name:           req.Name,
		Description:    req.Description,
		EstimatedHours: req.EstimatedHours,
		RemainingHours: req.EstimatedHours,
		State:          taskStateNotStarted,
	}
	if err := h.repo.PutTask(task); err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to save task")
		return
	}

	recommend, ok := h.shouldRecommendBacklogDone(w, backlogItemID)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, taskResponse(task, recommend))
}

func (h *Handler) updateTaskRemainingHours(w http.ResponseWriter, r *http.Request, productID, backlogItemID, taskID string) {
	type reqBody struct {
		TenantID       string `json:"tenantId"`
		ActorID        string `json:"actorId"`
		RemainingHours int    `json:"remainingHours"`
	}
	var req reqBody
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.TenantID == "" || req.ActorID == "" {
		writeError(w, http.StatusBadRequest, "invalid-request", "tenantId and actorId are required")
		return
	}
	if req.RemainingHours < 0 {
		writeError(w, http.StatusBadRequest, "invalid-request", "remainingHours cannot be negative")
		return
	}

	if !h.authorizeAction(w, r, req.TenantID, req.ActorID, "task-update-hours") {
		return
	}

	task, ok := h.loadTaskForOperation(w, productID, backlogItemID, taskID)
	if !ok {
		return
	}

	task.RemainingHours = req.RemainingHours
	if task.State == taskStateDone && task.RemainingHours > 0 {
		task.State = taskStateInProgress
	}
	if err := h.repo.PutTask(task); err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to save task")
		return
	}

	recommend, ok := h.shouldRecommendBacklogDone(w, backlogItemID)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, taskResponse(task, recommend))
}

func (h *Handler) assignTask(w http.ResponseWriter, r *http.Request, productID, backlogItemID, taskID string) {
	type reqBody struct {
		TenantID   string `json:"tenantId"`
		ActorID    string `json:"actorId"`
		AssigneeID string `json:"assigneeId"`
	}
	var req reqBody
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.TenantID == "" || req.ActorID == "" || req.AssigneeID == "" {
		writeError(w, http.StatusBadRequest, "invalid-request", "tenantId, actorId, assigneeId are required")
		return
	}

	if !h.authorizeAction(w, r, req.TenantID, req.ActorID, "task-assign") {
		return
	}

	task, ok := h.loadTaskForOperation(w, productID, backlogItemID, taskID)
	if !ok {
		return
	}

	task.AssigneeID = req.AssigneeID
	if err := h.repo.PutTask(task); err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to save task")
		return
	}

	recommend, ok := h.shouldRecommendBacklogDone(w, backlogItemID)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, taskResponse(task, recommend))
}

func (h *Handler) startTask(w http.ResponseWriter, r *http.Request, productID, backlogItemID, taskID string) {
	type reqBody struct {
		TenantID string `json:"tenantId"`
		ActorID  string `json:"actorId"`
	}
	var req reqBody
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.TenantID == "" || req.ActorID == "" {
		writeError(w, http.StatusBadRequest, "invalid-request", "tenantId and actorId are required")
		return
	}

	if !h.authorizeAction(w, r, req.TenantID, req.ActorID, "task-start") {
		return
	}

	task, ok := h.loadTaskForOperation(w, productID, backlogItemID, taskID)
	if !ok {
		return
	}
	if task.State != taskStateNotStarted {
		writeError(w, http.StatusBadRequest, "invalid-transition", "task must be Not Started")
		return
	}

	task.State = taskStateInProgress
	if err := h.repo.PutTask(task); err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to save task")
		return
	}

	recommend, ok := h.shouldRecommendBacklogDone(w, backlogItemID)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, taskResponse(task, recommend))
}

func (h *Handler) markTaskDone(w http.ResponseWriter, r *http.Request, productID, backlogItemID, taskID string) {
	type reqBody struct {
		TenantID string `json:"tenantId"`
		ActorID  string `json:"actorId"`
	}
	var req reqBody
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.TenantID == "" || req.ActorID == "" {
		writeError(w, http.StatusBadRequest, "invalid-request", "tenantId and actorId are required")
		return
	}

	if !h.authorizeAction(w, r, req.TenantID, req.ActorID, "task-done") {
		return
	}

	task, ok := h.loadTaskForOperation(w, productID, backlogItemID, taskID)
	if !ok {
		return
	}
	if task.State != taskStateInProgress {
		writeError(w, http.StatusBadRequest, "invalid-transition", "task must be In Progress")
		return
	}
	if task.RemainingHours != 0 {
		writeError(w, http.StatusBadRequest, "invalid-transition", "task can be marked Done only when remainingHours is zero")
		return
	}

	task.State = taskStateDone
	if err := h.repo.PutTask(task); err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to save task")
		return
	}

	recommend, ok := h.shouldRecommendBacklogDone(w, backlogItemID)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, taskResponse(task, recommend))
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

	return h.authorizeAction(w, r, req.TenantID, req.ActorID, action)
}

func (h *Handler) authorizeAction(w http.ResponseWriter, r *http.Request, tenantID, actorID, action string) bool {
	if tenantID == "" || actorID == "" {
		writeError(w, http.StatusBadRequest, "invalid-request", "tenantId and actorId are required")
		return false
	}

	result, err := h.authz.Verify(r.Context(), VerifyRequest{
		TenantID:     tenantID,
		ActorID:      actorID,
		ResourceType: "task",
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

func (h *Handler) loadBacklogItemForTaskOperation(w http.ResponseWriter, productID, backlogItemID string) (BacklogItem, bool) {
	item, ok, err := h.repo.GetItem(backlogItemID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to load item")
		return BacklogItem{}, false
	}
	if !ok {
		writeError(w, http.StatusNotFound, "not-found", "backlog item not found")
		return BacklogItem{}, false
	}
	if item.ProductID != productID {
		writeError(w, http.StatusBadRequest, "invalid-transition", "backlog item must belong to requested product")
		return BacklogItem{}, false
	}
	return item, true
}

func (h *Handler) loadTaskForOperation(w http.ResponseWriter, productID, backlogItemID, taskID string) (Task, bool) {
	if _, ok := h.loadBacklogItemForTaskOperation(w, productID, backlogItemID); !ok {
		return Task{}, false
	}
	task, ok, err := h.repo.GetTask(taskID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to load task")
		return Task{}, false
	}
	if !ok {
		writeError(w, http.StatusNotFound, "not-found", "task not found")
		return Task{}, false
	}
	if task.BacklogItemID != backlogItemID {
		writeError(w, http.StatusBadRequest, "invalid-transition", "task does not belong to referenced backlog item")
		return Task{}, false
	}
	return task, true
}

func (h *Handler) shouldRecommendBacklogDone(w http.ResponseWriter, backlogItemID string) (bool, bool) {
	tasks, err := h.repo.ListTasksByBacklogItem(backlogItemID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal-error", "unable to load tasks")
		return false, false
	}
	if len(tasks) == 0 {
		return false, true
	}
	for _, task := range tasks {
		if task.State != taskStateDone {
			return false, true
		}
	}
	return true, true
}

func taskResponse(task Task, recommend bool) map[string]any {
	response := map[string]any{
		"taskId":         task.TaskID,
		"backlogItemId":  task.BacklogItemID,
		"name":           task.Name,
		"description":    task.Description,
		"estimatedHours": task.EstimatedHours,
		"remainingHours": task.RemainingHours,
		"state":          task.State,
	}
	if task.AssigneeID != "" {
		response["assigneeId"] = task.AssigneeID
	}
	if recommend {
		response["completionRecommendation"] = "mark-backlog-item-done"
	}
	return response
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
