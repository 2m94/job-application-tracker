package service

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
)

type Notifier struct {
	ses  *ses.Client
	from string
}

func NewNotifier(cfg aws.Config, from string) *Notifier {
	return &Notifier{
		ses:  ses.NewFromConfig(cfg),
		from: from,
	}
}

func (n *Notifier) SendStatusEmail(ctx context.Context, to, status string) error {
	// SES SendEmail here
	return nil
}
