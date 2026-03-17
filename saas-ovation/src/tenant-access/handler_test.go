package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func newTestHandler(t *testing.T) *Handler {
	t.Helper()
	repo, err := NewMembershipRepository(filepath.Join(t.TempDir(), "tenant-access.db"))
	if err != nil {
		t.Fatalf("new repo: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	return NewHandler(repo)
}

func postJSON(t *testing.T, h http.Handler, path string, payload any) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func TestRegisterAndVerifyAllowed(t *testing.T) {
	h := newTestHandler(t).Routes()

	register := postJSON(t, h, "/tenants/t1/team-members", map[string]string{
		"tenantId":     "t1",
		"teamMemberId": "u1",
	})
	if register.Code != http.StatusOK {
		t.Fatalf("register status = %d", register.Code)
	}

	verify := postJSON(t, h, "/tenant-access/verify", map[string]string{
		"tenantId":     "t1",
		"actorId":      "u1",
		"resourceType": "backlog-item",
		"action":       "schedule",
	})
	if verify.Code != http.StatusOK {
		t.Fatalf("verify status = %d", verify.Code)
	}
	var resp verifyResponse
	if err := json.Unmarshal(verify.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode verify response: %v", err)
	}
	if !resp.Allowed {
		t.Fatalf("expected allowed=true, got false")
	}
}

func TestVerifyUnregisteredDenied(t *testing.T) {
	h := newTestHandler(t).Routes()

	verify := postJSON(t, h, "/tenant-access/verify", map[string]string{
		"tenantId":     "t1",
		"actorId":      "u2",
		"resourceType": "backlog-item",
		"action":       "commit",
	})
	if verify.Code != http.StatusOK {
		t.Fatalf("verify status = %d", verify.Code)
	}
	var resp verifyResponse
	if err := json.Unmarshal(verify.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode verify response: %v", err)
	}
	if resp.Allowed {
		t.Fatalf("expected allowed=false, got true")
	}
	if resp.Reason != "team-member-not-registered-under-tenant" {
		t.Fatalf("unexpected deny reason: %q", resp.Reason)
	}
}

func TestRegisterDuplicateConflict(t *testing.T) {
	h := newTestHandler(t).Routes()

	_ = postJSON(t, h, "/tenants/t1/team-members", map[string]string{
		"tenantId":     "t1",
		"teamMemberId": "u1",
	})
	rr := postJSON(t, h, "/tenants/t1/team-members", map[string]string{
		"tenantId":     "t1",
		"teamMemberId": "u1",
	})
	if rr.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rr.Code)
	}
}
