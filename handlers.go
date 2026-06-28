package handlers

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/yourusername/finance-app/internal/models"
	"github.com/yourusername/finance-app/internal/services"
	"github.com/yourusername/finance-app/pkg/response"
)

type Handler struct {
	svc *services.FinanceService
}

func NewHandler(svc *services.FinanceService) *Handler {
	return &Handler{svc: svc}
}

// extractUserID extrai o userID do token JWT no header Authorization
func (h *Handler) extractUserID(req events.APIGatewayProxyRequest) (string, error) {
	auth := req.Headers["Authorization"]
	if auth == "" {
		auth = req.Headers["authorization"]
	}
	token := strings.TrimPrefix(auth, "Bearer ")
	return services.ValidateJWT(token)
}

// ─── AUTH ─────────────────────────────────────────────────────────────────────

func (h *Handler) Register(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body models.RegisterRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return response.BadRequest("invalid request body"), nil
	}

	res, err := h.svc.Register(ctx, body)
	if err != nil {
		return response.BadRequest(err.Error()), nil
	}
	return response.Created(res), nil
}

func (h *Handler) Login(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body models.LoginRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return response.BadRequest("invalid request body"), nil
	}

	res, err := h.svc.Login(ctx, body)
	if err != nil {
		return response.Unauthorized(err.Error()), nil
	}
	return response.OK(res), nil
}

// ─── TRANSACTIONS ─────────────────────────────────────────────────────────────

func (h *Handler) CreateTransaction(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID, err := h.extractUserID(req)
	if err != nil {
		return response.Unauthorized("invalid token"), nil
	}

	var body models.CreateTransactionRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return response.BadRequest("invalid request body"), nil
	}

	tx, err := h.svc.CreateTransaction(ctx, userID, body)
	if err != nil {
		return response.InternalError(err.Error()), nil
	}
	return response.Created(tx), nil
}

func (h *Handler) ListTransactions(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID, err := h.extractUserID(req)
	if err != nil {
		return response.Unauthorized("invalid token"), nil
	}

	txs, err := h.svc.GetTransactions(ctx, userID, 50)
	if err != nil {
		return response.InternalError(err.Error()), nil
	}
	return response.OK(txs), nil
}

func (h *Handler) DeleteTransaction(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID, err := h.extractUserID(req)
	if err != nil {
		return response.Unauthorized("invalid token"), nil
	}

	txID := req.PathParameters["id"]
	if err := h.svc.DeleteTransaction(ctx, userID, txID); err != nil {
		return response.InternalError(err.Error()), nil
	}
	return response.OK(map[string]string{"message": "deleted"}), nil
}

// ─── INVESTMENTS ──────────────────────────────────────────────────────────────

func (h *Handler) CreateInvestment(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID, err := h.extractUserID(req)
	if err != nil {
		return response.Unauthorized("invalid token"), nil
	}

	var body models.CreateInvestmentRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return response.BadRequest("invalid request body"), nil
	}

	inv, err := h.svc.CreateInvestment(ctx, userID, body)
	if err != nil {
		return response.InternalError(err.Error()), nil
	}
	return response.Created(inv), nil
}

func (h *Handler) ListInvestments(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID, err := h.extractUserID(req)
	if err != nil {
		return response.Unauthorized("invalid token"), nil
	}

	invs, err := h.svc.GetInvestments(ctx, userID)
	if err != nil {
		return response.InternalError(err.Error()), nil
	}
	return response.OK(invs), nil
}

func (h *Handler) DeleteInvestment(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID, err := h.extractUserID(req)
	if err != nil {
		return response.Unauthorized("invalid token"), nil
	}

	invID := req.PathParameters["id"]
	if err := h.svc.DeleteInvestment(ctx, userID, invID); err != nil {
		return response.InternalError(err.Error()), nil
	}
	return response.OK(map[string]string{"message": "deleted"}), nil
}

// ─── GOALS ────────────────────────────────────────────────────────────────────

func (h *Handler) CreateGoal(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID, err := h.extractUserID(req)
	if err != nil {
		return response.Unauthorized("invalid token"), nil
	}

	var body models.CreateGoalRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return response.BadRequest("invalid request body"), nil
	}

	goal, err := h.svc.CreateGoal(ctx, userID, body)
	if err != nil {
		return response.InternalError(err.Error()), nil
	}
	return response.Created(goal), nil
}

func (h *Handler) ListGoals(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID, err := h.extractUserID(req)
	if err != nil {
		return response.Unauthorized("invalid token"), nil
	}

	goals, err := h.svc.GetGoals(ctx, userID)
	if err != nil {
		return response.InternalError(err.Error()), nil
	}
	return response.OK(goals), nil
}

func (h *Handler) UpdateGoalProgress(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID, err := h.extractUserID(req)
	if err != nil {
		return response.Unauthorized("invalid token"), nil
	}

	goalID := req.PathParameters["id"]
	var body struct {
		Amount float64 `json:"amount"`
	}
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return response.BadRequest("invalid request body"), nil
	}

	goal, err := h.svc.UpdateGoalProgress(ctx, userID, goalID, body.Amount)
	if err != nil {
		return response.InternalError(err.Error()), nil
	}
	return response.OK(goal), nil
}

// ─── BUDGET ───────────────────────────────────────────────────────────────────

func (h *Handler) CreateBudget(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID, err := h.extractUserID(req)
	if err != nil {
		return response.Unauthorized("invalid token"), nil
	}

	var body models.CreateBudgetRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return response.BadRequest("invalid request body"), nil
	}

	budget, err := h.svc.CreateBudget(ctx, userID, body)
	if err != nil {
		return response.InternalError(err.Error()), nil
	}
	return response.Created(budget), nil
}

func (h *Handler) ListBudgets(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID, err := h.extractUserID(req)
	if err != nil {
		return response.Unauthorized("invalid token"), nil
	}

	month := req.QueryStringParameters["month"]
	if month == "" {
		return response.BadRequest("month param required (e.g. 2024-01)"), nil
	}

	budgets, err := h.svc.GetBudgets(ctx, userID, month)
	if err != nil {
		return response.InternalError(err.Error()), nil
	}
	return response.OK(budgets), nil
}

// ─── SUMMARY ──────────────────────────────────────────────────────────────────

func (h *Handler) GetSummary(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID, err := h.extractUserID(req)
	if err != nil {
		return response.Unauthorized("invalid token"), nil
	}

	summary, err := h.svc.GetSummary(ctx, userID)
	if err != nil {
		return response.InternalError(err.Error()), nil
	}
	return response.OK(summary), nil
}
