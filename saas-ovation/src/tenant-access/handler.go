package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type Handler struct {
	repo *MembershipRepository
}

type registerRequest struct {
	TenantID     string `json:"tenantId"`
	TeamMemberID string `json:"teamMemberId"`
}

type registerResponse struct {
	TenantID           string `json:"tenantId"`
	TeamMemberID       string `json:"teamMemberId"`
	RegistrationStatus string `json:"registrationStatus"`
}

type verifyRequest struct {
	TenantID     string `json:"tenantId"`
	ActorID      string `json:"actorId"`
	ResourceType string `json:"resourceType"`
	Action       string `json:"action"`
}

type verifyResponse struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason"`
}

func NewHandler(repo *MembershipRepository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /tenants/", h.registerTeamMemberUnderTenant)
	mux.HandleFunc("POST /tenant-access/verify", h.verifyTeamMemberAccess)
	return mux
}

func (h *Handler) registerTeamMemberUnderTenant(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/tenants/")
	parts := strings.Split(path, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] != "team-members" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "route-not-found"})
		return
	}
	tenantID := parts[0]

	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid-request", "message": "invalid json"})
		return
	}

	if req.TenantID == "" || req.TeamMemberID == "" || req.TenantID != tenantID {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid-request", "message": "tenantId and teamMemberId are required"})
		return
	}

	if err := h.repo.Register(req.TenantID, req.TeamMemberID); err != nil {
		if errors.Is(err, errAlreadyRegistered) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "already-registered"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal-error"})
		return
	}

	writeJSON(w, http.StatusOK, registerResponse{
		TenantID:           req.TenantID,
		TeamMemberID:       req.TeamMemberID,
		RegistrationStatus: "registered",
	})
}

func (h *Handler) verifyTeamMemberAccess(w http.ResponseWriter, r *http.Request) {
	var req verifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid-request", "message": "invalid json"})
		return
	}

	if req.TenantID == "" || req.ActorID == "" || req.ResourceType == "" || req.Action == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid-request", "message": "tenantId, actorId, resourceType, and action are required"})
		return
	}

	allowed, err := h.repo.IsRegistered(req.TenantID, req.ActorID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal-error"})
		return
	}

	if allowed {
		writeJSON(w, http.StatusOK, verifyResponse{Allowed: true, Reason: "allowed"})
		return
	}

	writeJSON(w, http.StatusOK, verifyResponse{Allowed: false, Reason: "team-member-not-registered-under-tenant"})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
