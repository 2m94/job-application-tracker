package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
)
// Handles: PUT /applications/{id}/status
func (r *Router) updateStatus(
	ctx context.Context,
	req events.APIGatewayV2HTTPRequest,
) (events.APIGatewayV2HTTPResponse, error) {

	// Expected path: /applications/{id}/status
	parts := strings.Split(req.RawPath, "/")
	if len(parts) < 4 {
		return respond(http.StatusBadRequest, "missing application id")
	}

	appID := parts[2]
	userID := req.Headers["x-user-id"] // placeholder auth

	if userID == "" {
		return respond(http.StatusUnauthorized, "missing user id")
	}

	var body UpdateStatusReq
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return respond(http.StatusBadRequest, "invalid request body")
	}

	if body.Status == "" {
		return respond(http.StatusBadRequest, "status is required")
	}

	// Optional: enforce allowed statuses
	switch body.Status {
	case "APPLIED", "INTERVIEW", "OFFER", "REJECTED":
		// ok
	default:
		return respond(http.StatusBadRequest, "invalid status value")
	}

	updatedAt := time.Now().UTC().Format(time.RFC3339)

	// Update DynamoDB
	if err := r.repo.UpdateStatus(ctx, userID, appID, body.Status, updatedAt); err != nil {
		return respond(http.StatusInternalServerError, "failed to update status")
	}

	// Send notification email if provided
	if body.Email != "" {
		_ = r.notifier.SendStatusEmail(ctx, body.Email, body.Status)
	}

	return respond(http.StatusOK, "status updated")
}
