package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/aws/aws-lambda-go/events"
)
// Handles: POST /applications
func (r *Router) create(
	ctx context.Context,
	req events.APIGatewayV2HTTPRequest,
) (events.APIGatewayV2HTTPResponse, error) {

	// 1️⃣ Auth (placeholder)
	userID := req.Headers["x-user-id"]
	if userID == "" {
		return respond(http.StatusUnauthorized, "missing user id")
	}

	// 2️⃣ Parse request body
	var body CreateAppReq
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return respond(http.StatusBadRequest, "invalid request body")
	}

	// 3️⃣ Validate input
	if body.Company == "" || body.Role == "" {
		return respond(http.StatusBadRequest, "company and role are required")
	}

	// 4️⃣ Create domain model
	now := time.Now().UTC().Format(time.RFC3339)
	app := JobApplication{
		ID:        generateID(),
		UserID:    userID,
		Company:   body.Company,
		Role:      body.Role,
		Status:    "APPLIED",
		Location:  body.Location,
		SalaryMin: body.SalaryMin,
		SalaryMax: body.SalaryMax,
		Notes:     body.Notes,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// 5️⃣ Persist
	if err := r.repo.Create(ctx, app); err != nil {
		return respond(http.StatusInternalServerError, "failed to create application")
	}

	return jsonResponse(http.StatusCreated, app)
}
type CreateAppReq struct {
	Company   string `json:"company"`
	Role      string `json:"role"`
	Location  string `json:"location"`
	SalaryMin int    `json:"salaryMin"`
	SalaryMax int    `json:"salaryMax"`
	Notes     string `json:"notes"`
}

type JobApplication struct {
	ID        string
	UserID    string
	Company   string
	Role      string
	Status    string
	Location  string
	SalaryMin int
	SalaryMax int
	Notes     string
	CreatedAt string
	UpdatedAt string
}

func (r *DynamoRepo) Create(ctx context.Context, app model.JobApplication) error {
	// PutItem implementation
	return nil
}

func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
