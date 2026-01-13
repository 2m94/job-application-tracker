package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/aws/aws-lambda-go/events"
)

// Handles:
// GET /applications/{id}
// GET /applications?status=INTERVIEW
func (r *Router) getApplications(
	ctx context.Context,
	req events.APIGatewayV2HTTPRequest,
) (events.APIGatewayV2HTTPResponse, error) {

	userID := req.Headers["x-user-id"] // placeholder auth
	if userID == "" {
		return respond(http.StatusUnauthorized, "missing user id")
	}

	// Case 1: Get by ID
	if strings.HasPrefix(req.RawPath, "/applications/") {
		parts := strings.Split(req.RawPath, "/")
		if len(parts) < 3 {
			return respond(http.StatusBadRequest, "missing application id")
		}
		appID := parts[2]
		return r.getByID(ctx, userID, appID)
	}

	// Case 2: List by status
	status := req.QueryStringParameters["status"]
	return r.listByStatus(ctx, userID, status)
}

func (r *Router) getByID(
	ctx context.Context,
	userID string,
	appID string,
) (events.APIGatewayV2HTTPResponse, error) {

	app, err := r.repo.GetByID(ctx, userID, appID)
	if err != nil {
		return respond(http.StatusNotFound, "application not found")
	}

	return jsonResponse(http.StatusOK, app)
}

func (r *Router) listByStatus(
	ctx context.Context,
	userID string,
	status string,
) (events.APIGatewayV2HTTPResponse, error) {

	apps, nextToken, err := r.repo.ListByStatus(ctx, userID, status)
	if err != nil {
		return respond(http.StatusInternalServerError, "failed to query applications")
	}

	resp := map[string]interface{}{
		"items": apps,
	}

	if nextToken != "" {
		resp["nextToken"] = nextToken
	}

	return jsonResponse(http.StatusOK, resp)
}
