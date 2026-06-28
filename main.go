package main

import (
	"context"
	"log"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/yourusername/finance-app/internal/handlers"
	"github.com/yourusername/finance-app/internal/repository"
	"github.com/yourusername/finance-app/internal/services"
	"github.com/yourusername/finance-app/pkg/response"
)

var h *handlers.Handler

func init() {
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Fatalf("load aws config: %v", err)
	}

	db := dynamodb.NewFromConfig(cfg)
	repo := repository.NewDynamoRepository(db)
	svc := services.NewFinanceService(repo)
	h = handlers.NewHandler(svc)
}

func router(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	// CORS preflight
	if req.HTTPMethod == "OPTIONS" {
		return response.OK(nil), nil
	}

	method := req.HTTPMethod
	path := req.Resource // usa o resource pattern do API Gateway ex: /transactions/{id}

	switch {
	// Auth
	case method == "POST" && path == "/auth/register":
		return h.Register(ctx, req)
	case method == "POST" && path == "/auth/login":
		return h.Login(ctx, req)

	// Transactions
	case method == "GET" && path == "/transactions":
		return h.ListTransactions(ctx, req)
	case method == "POST" && path == "/transactions":
		return h.CreateTransaction(ctx, req)
	case method == "DELETE" && path == "/transactions/{id}":
		return h.DeleteTransaction(ctx, req)

	// Investments
	case method == "GET" && path == "/investments":
		return h.ListInvestments(ctx, req)
	case method == "POST" && path == "/investments":
		return h.CreateInvestment(ctx, req)
	case method == "DELETE" && path == "/investments/{id}":
		return h.DeleteInvestment(ctx, req)

	// Goals
	case method == "GET" && path == "/goals":
		return h.ListGoals(ctx, req)
	case method == "POST" && path == "/goals":
		return h.CreateGoal(ctx, req)
	case method == "PUT" && path == "/goals/{id}/progress":
		return h.UpdateGoalProgress(ctx, req)

	// Budget
	case method == "GET" && path == "/budgets":
		return h.ListBudgets(ctx, req)
	case method == "POST" && path == "/budgets":
		return h.CreateBudget(ctx, req)

	// Summary
	case method == "GET" && path == "/summary":
		return h.GetSummary(ctx, req)

	default:
		return response.NotFound("route not found"), nil
	}
}

func main() {
	lambda.Start(router)
}
