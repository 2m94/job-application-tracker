package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	ddb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	ddbtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/ses"
)

type App struct {
	DDB       *ddb.Client
	SES       *ses.Client
	TableName string
	FromEmail string
}

type CreateAppReq struct {
	UserID    string `json:"userId"`
	Company   string `json:"company"`
	Role      string `json:"role"`
	Location  string `json:"location"`
	SalaryMin int    `json:"salaryMin"`
	SalaryMax int    `json:"salaryMax"`
	Notes     string `json:"notes"`
}

type UpdateStatusReq struct {
	Status string `json:"status"`
	Email  string `json:"email,omitempty"`
}

type JobApp struct {
	ApplicationID string `json:"applicationId"`
	UserID        string `json:"userId"`
	Company       string `json:"company"`
	Role          string `json:"role"`
	Status        string `json:"status"`
	Location      string `json:"location"`
	SalaryMin     int    `json:"salaryMin"`
	SalaryMax     int    `json:"salaryMax"`
	Notes         string `json:"notes"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
}

func main() {
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		panic(err)
	}

	app := &App{
		DDB:       ddb.NewFromConfig(cfg),
		SES:       ses.NewFromConfig(cfg),
		TableName: os.Getenv("TABLE_NAME"),
		FromEmail: os.Getenv("FROM_EMAIL"),
	}

	lambda.Start(app.router)
}

