package handler

import (
	"context"
	"strings"

	"github.com/aws/aws-lambda-go/events"
)

type Router struct {
	repo     Repository
	notifier Notifier
}

func NewRouter(r Repository, n Notifier) *Router {
	return &Router{repo: r, notifier: n}
}

func (r *Router) Handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	switch {
	case req.RequestContext.HTTP.Method == "POST" && req.RawPath == "/applications":
		return r.create(ctx, req)
	case strings.Contains(req.RawPath, "/status"):
		return r.updateStatus(ctx, req)
	default:
		return notFound()
	}
}
