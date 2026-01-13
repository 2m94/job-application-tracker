package repository

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	ddb "github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"job-tracker/internal/model"
)

type DynamoRepo struct {
	db    *ddb.Client
	table string
}

func NewDynamoRepo(cfg aws.Config, table string) *DynamoRepo {
	return &DynamoRepo{
		db:    ddb.NewFromConfig(cfg),
		table: table,
	}
}

func (r *DynamoRepo) Create(ctx context.Context, app model.JobApplication) error {
	// PutItem logic here
	return nil
}

func (r *DynamoRepo) UpdateStatus(ctx context.Context, id, status string) error {
	// UpdateItem logic here
	return nil
}
