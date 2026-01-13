package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/aws/aws-lambda-go/events"
)
func (r *Router) deleteApplication(
	ctx context.Context,
	req events.APIGatewayV2HTTPRequest,
) (events.APIGatewayV2HTTPResponse, error) {

	// Expected path: /applications/{id}
	parts := strings.Split(req.RawPath, "/")
	if len(parts) < 3 {
		return respond(http.StatusBadRequest, "missing application id")
	}

	appID := parts[2]
	userID := req.Headers["x-user-id"] // simple placeholder auth

	if userID == "" {
		return respond(http.StatusUnauthorized, "missing user id")
	}

	err := r.repo.Delete(ctx, userID, appID)
	if err != nil {
		return respond(http.StatusInternalServerError, "failed to delete application")
	}

	return respond(http.StatusNoContent, "")
}
