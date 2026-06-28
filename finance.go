package services

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/yourusername/finance-app/internal/models"
	"github.com/yourusername/finance-app/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type FinanceService struct {
	repo *repository.DynamoRepository
}

func NewFinanceService(repo *repository.DynamoRepository) *FinanceService {
	return &FinanceService{repo: repo}
}

// ─── AUTH ─────────────────────────────────────────────────────────────────────

func (s *FinanceService) Register(ctx context.Context, req models.RegisterRequest) (*models.AuthResponse, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	now := time.Now()
	user := &models.User{
		ID:        uuid.NewString(),
		Name:      req.Name,
		Email:     req.Email,
		Password:  string(hashed),
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	token, err := generateJWT(user.ID)
	if err != nil {
		return nil, err
	}

	return &models.AuthResponse{Token: token, User: *user}, nil
}

func (s *FinanceService) Login(ctx context.Context, req models.LoginRequest) (*models.AuthResponse, error) {
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	token, err := generateJWT(user.ID)
	if err != nil {
		return nil, err
	}

	return &models.AuthResponse{Token: token, User: *user}, nil
}

func generateJWT(userID string) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-in-production"
	}

	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
		"iat": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ValidateJWT(tokenStr string) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-in-production"
	}

	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", fmt.Errorf("invalid token")
	}

	userID, ok := claims["sub"].(string)
	if !ok {
		return "", fmt.Errorf("invalid token claims")
	}

	return userID, nil
}

// ─── TRANSACTIONS ─────────────────────────────────────────────────────────────

func (s *FinanceService) CreateTransaction(ctx context.Context, userID string, req models.CreateTransactionRequest) (*models.Transaction, error) {
	now := time.Now()
	tx := &models.Transaction{
		ID:          uuid.NewString(),
		UserID:      userID,
		Type:        req.Type,
		Category:    req.Category,
		Amount:      req.Amount,
		Description: req.Description,
		Date:        req.Date,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.CreateTransaction(ctx, tx); err != nil {
		return nil, err
	}
	return tx, nil
}

func (s *FinanceService) GetTransactions(ctx context.Context, userID string, limit int32) ([]models.Transaction, error) {
	return s.repo.GetTransactionsByUser(ctx, userID, limit)
}

func (s *FinanceService) DeleteTransaction(ctx context.Context, userID, txID string) error {
	return s.repo.DeleteTransaction(ctx, userID, txID)
}

// ─── INVESTMENTS ──────────────────────────────────────────────────────────────

func (s *FinanceService) CreateInvestment(ctx context.Context, userID string, req models.CreateInvestmentRequest) (*models.Investment, error) {
	now := time.Now()
	inv := &models.Investment{
		ID:            uuid.NewString(),
		UserID:        userID,
		Name:          req.Name,
		Type:          req.Type,
		Ticker:        req.Ticker,
		Quantity:      req.Quantity,
		PurchasePrice: req.PurchasePrice,
		CurrentPrice:  req.CurrentPrice,
		PurchaseDate:  req.PurchaseDate,
		Broker:        req.Broker,
		Notes:         req.Notes,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repo.CreateInvestment(ctx, inv); err != nil {
		return nil, err
	}
	return inv, nil
}

func (s *FinanceService) GetInvestments(ctx context.Context, userID string) ([]models.Investment, error) {
	return s.repo.GetInvestmentsByUser(ctx, userID)
}

func (s *FinanceService) UpdateInvestment(ctx context.Context, userID string, inv *models.Investment) error {
	if inv.UserID != userID {
		return fmt.Errorf("unauthorized")
	}
	return s.repo.UpdateInvestment(ctx, inv)
}

func (s *FinanceService) DeleteInvestment(ctx context.Context, userID, invID string) error {
	return s.repo.DeleteInvestment(ctx, userID, invID)
}

// ─── GOALS ────────────────────────────────────────────────────────────────────

func (s *FinanceService) CreateGoal(ctx context.Context, userID string, req models.CreateGoalRequest) (*models.Goal, error) {
	now := time.Now()
	goal := &models.Goal{
		ID:            uuid.NewString(),
		UserID:        userID,
		Name:          req.Name,
		TargetAmount:  req.TargetAmount,
		CurrentAmount: req.CurrentAmount,
		Deadline:      req.Deadline,
		Category:      req.Category,
		Status:        models.GoalActive,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repo.CreateGoal(ctx, goal); err != nil {
		return nil, err
	}
	return goal, nil
}

func (s *FinanceService) GetGoals(ctx context.Context, userID string) ([]models.Goal, error) {
	return s.repo.GetGoalsByUser(ctx, userID)
}

func (s *FinanceService) UpdateGoalProgress(ctx context.Context, userID, goalID string, amount float64) (*models.Goal, error) {
	goals, err := s.repo.GetGoalsByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	var target *models.Goal
	for i := range goals {
		if goals[i].ID == goalID {
			target = &goals[i]
			break
		}
	}
	if target == nil {
		return nil, fmt.Errorf("goal not found")
	}

	target.CurrentAmount += amount
	if target.CurrentAmount >= target.TargetAmount {
		target.Status = models.GoalCompleted
	}

	if err := s.repo.UpdateGoal(ctx, target); err != nil {
		return nil, err
	}
	return target, nil
}

// ─── BUDGET ───────────────────────────────────────────────────────────────────

func (s *FinanceService) CreateBudget(ctx context.Context, userID string, req models.CreateBudgetRequest) (*models.Budget, error) {
	now := time.Now()
	budget := &models.Budget{
		ID:        uuid.NewString(),
		UserID:    userID,
		Category:  req.Category,
		Limit:     req.Limit,
		Month:     req.Month,
		Spent:     0,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repo.CreateOrUpdateBudget(ctx, budget); err != nil {
		return nil, err
	}
	return budget, nil
}

func (s *FinanceService) GetBudgets(ctx context.Context, userID, month string) ([]models.Budget, error) {
	return s.repo.GetBudgetsByUserAndMonth(ctx, userID, month)
}

// ─── SUMMARY ──────────────────────────────────────────────────────────────────

func (s *FinanceService) GetSummary(ctx context.Context, userID string) (*models.Summary, error) {
	txs, err := s.repo.GetTransactionsByUser(ctx, userID, 0)
	if err != nil {
		return nil, err
	}

	invs, err := s.repo.GetInvestmentsByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	goals, err := s.repo.GetGoalsByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	summary := &models.Summary{}
	categoryMap := make(map[string]float64)

	for _, tx := range txs {
		if tx.Type == models.TransactionIncome {
			summary.TotalIncome += tx.Amount
		} else {
			summary.TotalExpenses += tx.Amount
			categoryMap[tx.Category] += tx.Amount
		}
	}
	summary.TotalBalance = summary.TotalIncome - summary.TotalExpenses

	for _, inv := range invs {
		invested := inv.PurchasePrice * inv.Quantity
		current := inv.CurrentPrice * inv.Quantity
		summary.TotalInvested += invested
		summary.InvestmentReturn += current - invested
	}

	for _, g := range goals {
		progress := 0.0
		if g.TargetAmount > 0 {
			progress = (g.CurrentAmount / g.TargetAmount) * 100
		}
		summary.GoalsProgress = append(summary.GoalsProgress, models.GoalProgress{
			GoalID:        g.ID,
			Name:          g.Name,
			Progress:      progress,
			TargetAmount:  g.TargetAmount,
			CurrentAmount: g.CurrentAmount,
		})
	}

	for cat, amount := range categoryMap {
		pct := 0.0
		if summary.TotalExpenses > 0 {
			pct = (amount / summary.TotalExpenses) * 100
		}
		summary.CategoryBreakdown = append(summary.CategoryBreakdown, models.CategoryBreakdown{
			Category: cat,
			Amount:   amount,
			Percent:  pct,
		})
	}

	return summary, nil
}
