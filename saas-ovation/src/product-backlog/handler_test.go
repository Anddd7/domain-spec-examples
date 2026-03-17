package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

type authzStub struct {
	allow  bool
	reason string
}

func (a authzStub) Verify(context.Context, VerifyRequest) (VerifyResponse, error) {
	if a.allow {
		return VerifyResponse{Allowed: true, Reason: "allowed"}, nil
	}
	return VerifyResponse{Allowed: false, Reason: a.reason}, nil
}

func newBacklogTestHandler(t *testing.T, authz Authorizer) (*Handler, *BacklogRepository) {
	t.Helper()
	repo, err := NewBacklogRepository(filepath.Join(t.TempDir(), "product-backlog.db"))
	if err != nil {
		t.Fatalf("new repo: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	return NewHandler(repo, authz), repo
}

func post(t *testing.T, h http.Handler, path string, payload any) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func decodeMap(t *testing.T, rr *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return out
}

func TestContractFlowCreateToDone(t *testing.T) {
	h, _ := newBacklogTestHandler(t, authzStub{allow: true})
	routes := h.Routes()

	createProduct := post(t, routes, "/products", map[string]any{
		"tenantId":    "t1",
		"name":        "Prod",
		"description": "Desc",
	})
	if createProduct.Code != http.StatusOK {
		t.Fatalf("create product status = %d", createProduct.Code)
	}
	p := decodeMap(t, createProduct)
	productID := p["productId"].(string)

	addItem := post(t, routes, "/products/"+productID+"/backlog-items", map[string]any{
		"tenantId":    "t1",
		"summary":     "Story",
		"storyPoints": 3,
		"priority":    "High",
	})
	if addItem.Code != http.StatusOK {
		t.Fatalf("add item status = %d body=%s", addItem.Code, addItem.Body.String())
	}
	item := decodeMap(t, addItem)
	itemID := item["backlogItemId"].(string)

	createSprint := post(t, routes, "/products/"+productID+"/sprints", map[string]any{
		"tenantId":  "t1",
		"name":      "S1",
		"goal":      "Ship",
		"startDate": "2026-03-17",
		"endDate":   "2026-03-20",
	})
	if createSprint.Code != http.StatusOK {
		t.Fatalf("create sprint status = %d", createSprint.Code)
	}
	sprint := decodeMap(t, createSprint)
	sprintID := sprint["sprintId"].(string)

	schedule := post(t, routes, "/products/"+productID+"/sprints/"+sprintID+"/backlog-items/"+itemID+"/schedule", map[string]any{
		"tenantId": "t1",
		"actorId":  "u1",
	})
	if schedule.Code != http.StatusOK {
		t.Fatalf("schedule status = %d body=%s", schedule.Code, schedule.Body.String())
	}
	if decodeMap(t, schedule)["state"] != "Scheduled" {
		t.Fatalf("expected Scheduled")
	}

	commit := post(t, routes, "/products/"+productID+"/sprints/"+sprintID+"/backlog-items/"+itemID+"/commit", map[string]any{
		"tenantId": "t1",
		"actorId":  "u1",
	})
	if commit.Code != http.StatusOK {
		t.Fatalf("commit status = %d", commit.Code)
	}
	if decodeMap(t, commit)["state"] != "Committed" {
		t.Fatalf("expected Committed")
	}

	done := post(t, routes, "/products/"+productID+"/sprints/"+sprintID+"/backlog-items/"+itemID+"/done", map[string]any{
		"tenantId": "t1",
		"actorId":  "u1",
	})
	if done.Code != http.StatusOK {
		t.Fatalf("done status = %d", done.Code)
	}
	if decodeMap(t, done)["state"] != "Done" {
		t.Fatalf("expected Done")
	}
}

func TestScheduleRejectsCrossProductPair(t *testing.T) {
	h, _ := newBacklogTestHandler(t, authzStub{allow: true})
	routes := h.Routes()

	p1 := decodeMap(t, post(t, routes, "/products", map[string]any{"tenantId": "t1", "name": "P1", "description": "D1"}))
	p2 := decodeMap(t, post(t, routes, "/products", map[string]any{"tenantId": "t1", "name": "P2", "description": "D2"}))
	item := decodeMap(t, post(t, routes, "/products/"+p1["productId"].(string)+"/backlog-items", map[string]any{"tenantId": "t1", "summary": "S", "storyPoints": 2, "priority": "P"}))
	sprint := decodeMap(t, post(t, routes, "/products/"+p2["productId"].(string)+"/sprints", map[string]any{"tenantId": "t1", "name": "S", "goal": "G", "startDate": "2026-03-17", "endDate": "2026-03-20"}))

	rr := post(t, routes, "/products/"+p2["productId"].(string)+"/sprints/"+sprint["sprintId"].(string)+"/backlog-items/"+item["backlogItemId"].(string)+"/schedule", map[string]any{
		"tenantId": "t1",
		"actorId":  "u1",
	})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestScheduleRejectsAlreadyScheduled(t *testing.T) {
	h, _ := newBacklogTestHandler(t, authzStub{allow: true})
	routes := h.Routes()

	p := decodeMap(t, post(t, routes, "/products", map[string]any{"tenantId": "t1", "name": "P", "description": "D"}))
	item := decodeMap(t, post(t, routes, "/products/"+p["productId"].(string)+"/backlog-items", map[string]any{"tenantId": "t1", "summary": "S", "storyPoints": 2, "priority": "P"}))
	sprint := decodeMap(t, post(t, routes, "/products/"+p["productId"].(string)+"/sprints", map[string]any{"tenantId": "t1", "name": "S", "goal": "G", "startDate": "2026-03-17", "endDate": "2026-03-20"}))

	_ = post(t, routes, "/products/"+p["productId"].(string)+"/sprints/"+sprint["sprintId"].(string)+"/backlog-items/"+item["backlogItemId"].(string)+"/schedule", map[string]any{"tenantId": "t1", "actorId": "u1"})
	rr := post(t, routes, "/products/"+p["productId"].(string)+"/sprints/"+sprint["sprintId"].(string)+"/backlog-items/"+item["backlogItemId"].(string)+"/schedule", map[string]any{"tenantId": "t1", "actorId": "u1"})
	if rr.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rr.Code)
	}
}

func TestDeniedAccessDoesNotPersistTransition(t *testing.T) {
	h, repo := newBacklogTestHandler(t, authzStub{allow: false, reason: "team-member-not-registered-under-tenant"})
	routes := h.Routes()

	p := decodeMap(t, post(t, routes, "/products", map[string]any{"tenantId": "t1", "name": "P", "description": "D"}))
	item := decodeMap(t, post(t, routes, "/products/"+p["productId"].(string)+"/backlog-items", map[string]any{"tenantId": "t1", "summary": "S", "storyPoints": 2, "priority": "P"}))
	sprint := decodeMap(t, post(t, routes, "/products/"+p["productId"].(string)+"/sprints", map[string]any{"tenantId": "t1", "name": "S", "goal": "G", "startDate": "2026-03-17", "endDate": "2026-03-20"}))

	rr := post(t, routes, "/products/"+p["productId"].(string)+"/sprints/"+sprint["sprintId"].(string)+"/backlog-items/"+item["backlogItemId"].(string)+"/schedule", map[string]any{"tenantId": "t1", "actorId": "u1"})
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rr.Code)
	}

	stored, ok, err := repo.GetItem(item["backlogItemId"].(string))
	if err != nil || !ok {
		t.Fatalf("load item failed: ok=%v err=%v", ok, err)
	}
	if stored.State != "Planned" {
		t.Fatalf("expected state Planned, got %s", stored.State)
	}
	if stored.SprintID != "" {
		t.Fatalf("expected empty sprint assignment, got %s", stored.SprintID)
	}
}

func createProductAndBacklogItem(t *testing.T, routes http.Handler) (string, string) {
	t.Helper()
	p := decodeMap(t, post(t, routes, "/products", map[string]any{
		"tenantId":    "t1",
		"name":        "P",
		"description": "D",
	}))
	item := decodeMap(t, post(t, routes, "/products/"+p["productId"].(string)+"/backlog-items", map[string]any{
		"tenantId":    "t1",
		"summary":     "S",
		"storyPoints": 3,
		"priority":    "High",
	}))
	return p["productId"].(string), item["backlogItemId"].(string)
}

func TestTaskLifecycleFlowAndRecommendation(t *testing.T) {
	h, repo := newBacklogTestHandler(t, authzStub{allow: true})
	routes := h.Routes()
	productID, backlogItemID := createProductAndBacklogItem(t, routes)

	add := post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks", map[string]any{
		"tenantId":       "t1",
		"actorId":        "u1",
		"name":           "Task A",
		"description":    "Implement A",
		"estimatedHours": 6,
	})
	if add.Code != http.StatusOK {
		t.Fatalf("add task status=%d body=%s", add.Code, add.Body.String())
	}
	added := decodeMap(t, add)
	taskID := added["taskId"].(string)
	if added["state"] != "Not Started" {
		t.Fatalf("expected Not Started, got %v", added["state"])
	}

	start := post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks/"+taskID+"/start", map[string]any{
		"tenantId": "t1",
		"actorId":  "u1",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start task status=%d body=%s", start.Code, start.Body.String())
	}

	assign := post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks/"+taskID+"/assign", map[string]any{
		"tenantId":   "t1",
		"actorId":    "u1",
		"assigneeId": "u2",
	})
	if assign.Code != http.StatusOK {
		t.Fatalf("assign task status=%d body=%s", assign.Code, assign.Body.String())
	}
	if decodeMap(t, assign)["assigneeId"] != "u2" {
		t.Fatalf("expected assigneeId u2")
	}

	update := post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks/"+taskID+"/remaining-hours", map[string]any{
		"tenantId":       "t1",
		"actorId":        "u1",
		"remainingHours": 0,
	})
	if update.Code != http.StatusOK {
		t.Fatalf("update hours status=%d body=%s", update.Code, update.Body.String())
	}

	done := post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks/"+taskID+"/done", map[string]any{
		"tenantId": "t1",
		"actorId":  "u1",
	})
	if done.Code != http.StatusOK {
		t.Fatalf("done task status=%d body=%s", done.Code, done.Body.String())
	}
	out := decodeMap(t, done)
	if out["state"] != "Done" {
		t.Fatalf("expected Done, got %v", out["state"])
	}
	if out["completionRecommendation"] != "mark-backlog-item-done" {
		t.Fatalf("expected completion recommendation")
	}

	storedItem, ok, err := repo.GetItem(backlogItemID)
	if err != nil || !ok {
		t.Fatalf("load item failed: ok=%v err=%v", ok, err)
	}
	if storedItem.State != "Planned" {
		t.Fatalf("expected backlog item state unchanged Planned, got %s", storedItem.State)
	}
}

func TestTaskDeniedAccessDoesNotPersist(t *testing.T) {
	h, repo := newBacklogTestHandler(t, authzStub{allow: false, reason: "team-member-not-registered-under-tenant"})
	routes := h.Routes()
	productID, backlogItemID := createProductAndBacklogItem(t, routes)

	rr := post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks", map[string]any{
		"tenantId":       "t1",
		"actorId":        "u1",
		"name":           "Task A",
		"description":    "Implement A",
		"estimatedHours": 3,
	})
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rr.Code)
	}

	tasks, err := repo.ListTasksByBacklogItem(backlogItemID)
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("expected no persisted tasks, got %d", len(tasks))
	}
}

func TestTaskRejectsNegativeRemainingHours(t *testing.T) {
	h, _ := newBacklogTestHandler(t, authzStub{allow: true})
	routes := h.Routes()
	productID, backlogItemID := createProductAndBacklogItem(t, routes)
	added := decodeMap(t, post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks", map[string]any{
		"tenantId":       "t1",
		"actorId":        "u1",
		"name":           "Task A",
		"description":    "Implement A",
		"estimatedHours": 3,
	}))
	taskID := added["taskId"].(string)

	rr := post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks/"+taskID+"/remaining-hours", map[string]any{
		"tenantId":       "t1",
		"actorId":        "u1",
		"remainingHours": -1,
	})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestTaskDoneRequiresZeroRemainingHours(t *testing.T) {
	h, _ := newBacklogTestHandler(t, authzStub{allow: true})
	routes := h.Routes()
	productID, backlogItemID := createProductAndBacklogItem(t, routes)
	added := decodeMap(t, post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks", map[string]any{
		"tenantId":       "t1",
		"actorId":        "u1",
		"name":           "Task A",
		"description":    "Implement A",
		"estimatedHours": 3,
	}))
	taskID := added["taskId"].(string)
	_ = post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks/"+taskID+"/start", map[string]any{
		"tenantId": "t1",
		"actorId":  "u1",
	})

	rr := post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks/"+taskID+"/done", map[string]any{
		"tenantId": "t1",
		"actorId":  "u1",
	})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestTaskRejectsMismatchedBacklogItemReference(t *testing.T) {
	h, _ := newBacklogTestHandler(t, authzStub{allow: true})
	routes := h.Routes()
	productID, backlogItemA := createProductAndBacklogItem(t, routes)
	_, backlogItemB := createProductAndBacklogItem(t, routes)
	added := decodeMap(t, post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemA+"/tasks", map[string]any{
		"tenantId":       "t1",
		"actorId":        "u1",
		"name":           "Task A",
		"description":    "Implement A",
		"estimatedHours": 3,
	}))
	taskID := added["taskId"].(string)

	rr := post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemB+"/tasks/"+taskID+"/remaining-hours", map[string]any{
		"tenantId":       "t1",
		"actorId":        "u1",
		"remainingHours": 1,
	})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestTaskRecommendationOnlyAfterAllTasksDone(t *testing.T) {
	h, _ := newBacklogTestHandler(t, authzStub{allow: true})
	routes := h.Routes()
	productID, backlogItemID := createProductAndBacklogItem(t, routes)

	first := decodeMap(t, post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks", map[string]any{
		"tenantId":       "t1",
		"actorId":        "u1",
		"name":           "Task A",
		"description":    "Implement A",
		"estimatedHours": 2,
	}))
	second := decodeMap(t, post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks", map[string]any{
		"tenantId":       "t1",
		"actorId":        "u1",
		"name":           "Task B",
		"description":    "Implement B",
		"estimatedHours": 1,
	}))

	for _, id := range []string{first["taskId"].(string), second["taskId"].(string)} {
		_ = post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks/"+id+"/start", map[string]any{
			"tenantId": "t1",
			"actorId":  "u1",
		})
	}

	_ = post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks/"+first["taskId"].(string)+"/remaining-hours", map[string]any{
		"tenantId":       "t1",
		"actorId":        "u1",
		"remainingHours": 0,
	})
	firstDone := post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks/"+first["taskId"].(string)+"/done", map[string]any{
		"tenantId": "t1",
		"actorId":  "u1",
	})
	if firstDone.Code != http.StatusOK {
		t.Fatalf("first done status=%d", firstDone.Code)
	}
	if _, ok := decodeMap(t, firstDone)["completionRecommendation"]; ok {
		t.Fatalf("did not expect recommendation while one task is incomplete")
	}

	_ = post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks/"+second["taskId"].(string)+"/remaining-hours", map[string]any{
		"tenantId":       "t1",
		"actorId":        "u1",
		"remainingHours": 0,
	})
	secondDone := post(t, routes, "/products/"+productID+"/backlog-items/"+backlogItemID+"/tasks/"+second["taskId"].(string)+"/done", map[string]any{
		"tenantId": "t1",
		"actorId":  "u1",
	})
	if secondDone.Code != http.StatusOK {
		t.Fatalf("second done status=%d", secondDone.Code)
	}
	if decodeMap(t, secondDone)["completionRecommendation"] != "mark-backlog-item-done" {
		t.Fatalf("expected recommendation when all tasks done")
	}
}
