package main

import "time"

type Product struct {
	ProductID   string `json:"productId"`
	TenantID    string `json:"tenantId"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type BacklogItem struct {
	BacklogItemID string `json:"backlogItemId"`
	ProductID     string `json:"productId"`
	Summary       string `json:"summary"`
	StoryPoints   int    `json:"storyPoints"`
	Priority      string `json:"priority"`
	State         string `json:"state"`
	SprintID      string `json:"sprintId,omitempty"`
}

type Sprint struct {
	SprintID  string    `json:"sprintId"`
	ProductID string    `json:"productId"`
	Name      string    `json:"name"`
	Goal      string    `json:"goal"`
	StartDate time.Time `json:"startDate"`
	EndDate   time.Time `json:"endDate"`
}

type Task struct {
	TaskID         string `json:"taskId"`
	BacklogItemID  string `json:"backlogItemId"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	EstimatedHours int    `json:"estimatedHours"`
	RemainingHours int    `json:"remainingHours"`
	State          string `json:"state"`
	AssigneeID     string `json:"assigneeId,omitempty"`
}
