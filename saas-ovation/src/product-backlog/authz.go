package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type VerifyRequest struct {
	TenantID     string `json:"tenantId"`
	ActorID      string `json:"actorId"`
	ResourceType string `json:"resourceType"`
	Action       string `json:"action"`
}

type VerifyResponse struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason"`
}

type Authorizer interface {
	Verify(ctx context.Context, req VerifyRequest) (VerifyResponse, error)
}

type AuthzClient struct {
	verifyURL string
	http      *http.Client
}

func NewAuthzClient(verifyURL string) *AuthzClient {
	return &AuthzClient{
		verifyURL: verifyURL,
		http: &http.Client{
			Timeout: 2 * time.Second,
		},
	}
}

func (c *AuthzClient) Verify(ctx context.Context, req VerifyRequest) (VerifyResponse, error) {
	payload, err := json.Marshal(req)
	if err != nil {
		return VerifyResponse{}, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.verifyURL, bytes.NewReader(payload))
	if err != nil {
		return VerifyResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := c.http.Do(httpReq)
	if err != nil {
		return VerifyResponse{}, err
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		return VerifyResponse{}, fmt.Errorf("verify status: %d", httpResp.StatusCode)
	}

	var out VerifyResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&out); err != nil {
		return VerifyResponse{}, err
	}
	return out, nil
}
