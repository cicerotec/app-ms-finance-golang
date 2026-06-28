package models

import "time"

// User representa um usuário do sistema
type User struct {
	PK        string    `dynamodbav:"PK" json:"pk"`
	SK        string    `dynamodbav:"SK" json:"sk"`
	ID        string    `dynamodbav:"id" json:"id"`
	Name      string    `dynamodbav:"name" json:"name"`
	Email     string    `dynamodbav:"email" json:"email"`
	Password  string    `dynamodbav:"password" json:"-"`
	CreatedAt time.Time `dynamodbav:"created_at" json:"created_at"`
	UpdatedAt time.Time `dynamodbav:"updated_at" json:"updated_at"`
}

// Transaction representa uma transação financeira
type Transaction struct {
	PK          string          `dynamodbav:"PK" json:"pk"`
	SK          string          `dynamodbav:"SK" json:"sk"`
	ID          string          `dynamodbav:"id" json:"id"`
	UserID      string          `dynamodbav:"user_id" json:"user_id"`
	Type        TransactionType `dynamodbav:"type" json:"type"`
	Category    string          `dynamodbav:"category" json:"category"`
	Amount      float64         `dynamodbav:"amount" json:"amount"`
	Description string          `dynamodbav:"description" json:"description"`
	Date        time.Time       `dynamodbav:"date" json:"date"`
	CreatedAt   time.Time       `dynamodbav:"created_at" json:"created_at"`
	UpdatedAt   time.Time       `dynamodbav:"updated_at" json:"updated_at"`
}

// Investment representa um investimento
type Investment struct {
	PK              string         `dynamodbav:"PK" json:"pk"`
	SK              string         `dynamodbav:"SK" json:"sk"`
	ID              string         `dynamodbav:"id" json:"id"`
	UserID          string         `dynamodbav:"user_id" json:"user_id"`
	Name            string         `dynamodbav:"name" json:"name"`
	Type            InvestmentType `dynamodbav:"type" json:"type"`
	Ticker          string         `dynamodbav:"ticker" json:"ticker,omitempty"`
	Quantity        float64        `dynamodbav:"quantity" json:"quantity"`
	PurchasePrice   float64        `dynamodbav:"purchase_price" json:"purchase_price"`
	CurrentPrice    float64        `dynamodbav:"current_price" json:"current_price"`
	PurchaseDate    time.Time      `dynamodbav:"purchase_date" json:"purchase_date"`
	Broker          string         `dynamodbav:"broker" json:"broker,omitempty"`
	Notes           string         `dynamodbav:"notes" json:"notes,omitempty"`
	CreatedAt       time.Time      `dynamodbav:"created_at" json:"created_at"`
	UpdatedAt       time.Time      `dynamodbav:"updated_at" json:"updated_at"`
}

// Goal representa uma meta financeira
type Goal struct {
	PK           string    `dynamodbav:"PK" json:"pk"`
	SK           string    `dynamodbav:"SK" json:"sk"`
	ID           string    `dynamodbav:"id" json:"id"`
	UserID       string    `dynamodbav:"user_id" json:"user_id"`
	Name         string    `dynamodbav:"name" json:"name"`
	TargetAmount float64   `dynamodbav:"target_amount" json:"target_amount"`
	CurrentAmount float64  `dynamodbav:"current_amount" json:"current_amount"`
	Deadline     time.Time `dynamodbav:"deadline" json:"deadline"`
	Category     string    `dynamodbav:"category" json:"category"`
	Status       GoalStatus `dynamodbav:"status" json:"status"`
	CreatedAt    time.Time `dynamodbav:"created_at" json:"created_at"`
	UpdatedAt    time.Time `dynamodbav:"updated_at" json:"updated_at"`
}

// Budget representa um orçamento mensal
type Budget struct {
	PK        string    `dynamodbav:"PK" json:"pk"`
	SK        string    `dynamodbav:"SK" json:"sk"`
	ID        string    `dynamodbav:"id" json:"id"`
	UserID    string    `dynamodbav:"user_id" json:"user_id"`
	Category  string    `dynamodbav:"category" json:"category"`
	Limit     float64   `dynamodbav:"limit" json:"limit"`
	Month     string    `dynamodbav:"month" json:"month"` // formato: "2024-01"
	Spent     float64   `dynamodbav:"spent" json:"spent"`
	CreatedAt time.Time `dynamodbav:"created_at" json:"created_at"`
	UpdatedAt time.Time `dynamodbav:"updated_at" json:"updated_at"`
}

// Summary representa o resumo financeiro do usuário
type Summary struct {
	TotalBalance      float64            `json:"total_balance"`
	TotalIncome       float64            `json:"total_income"`
	TotalExpenses     float64            `json:"total_expenses"`
	TotalInvested     float64            `json:"total_invested"`
	InvestmentReturn  float64            `json:"investment_return"`
	GoalsProgress     []GoalProgress     `json:"goals_progress"`
	CategoryBreakdown []CategoryBreakdown `json:"category_breakdown"`
}

type GoalProgress struct {
	GoalID       string  `json:"goal_id"`
	Name         string  `json:"name"`
	Progress     float64 `json:"progress"` // percentual 0-100
	TargetAmount float64 `json:"target_amount"`
	CurrentAmount float64 `json:"current_amount"`
}

type CategoryBreakdown struct {
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
	Percent  float64 `json:"percent"`
}

// Tipos enumerados
type TransactionType string

const (
	TransactionIncome  TransactionType = "income"
	TransactionExpense TransactionType = "expense"
)

type InvestmentType string

const (
	InvestmentStock       InvestmentType = "stock"
	InvestmentFII         InvestmentType = "fii"
	InvestmentFixedIncome InvestmentType = "fixed_income"
	InvestmentCrypto      InvestmentType = "crypto"
	InvestmentFund        InvestmentType = "fund"
)

type GoalStatus string

const (
	GoalActive    GoalStatus = "active"
	GoalCompleted GoalStatus = "completed"
	GoalCancelled GoalStatus = "cancelled"
)

// Requests & Responses
type CreateTransactionRequest struct {
	Type        TransactionType `json:"type"`
	Category    string          `json:"category"`
	Amount      float64         `json:"amount"`
	Description string          `json:"description"`
	Date        time.Time       `json:"date"`
}

type CreateInvestmentRequest struct {
	Name          string         `json:"name"`
	Type          InvestmentType `json:"type"`
	Ticker        string         `json:"ticker,omitempty"`
	Quantity      float64        `json:"quantity"`
	PurchasePrice float64        `json:"purchase_price"`
	CurrentPrice  float64        `json:"current_price"`
	PurchaseDate  time.Time      `json:"purchase_date"`
	Broker        string         `json:"broker,omitempty"`
	Notes         string         `json:"notes,omitempty"`
}

type CreateGoalRequest struct {
	Name         string    `json:"name"`
	TargetAmount float64   `json:"target_amount"`
	CurrentAmount float64  `json:"current_amount"`
	Deadline     time.Time `json:"deadline"`
	Category     string    `json:"category"`
}

type CreateBudgetRequest struct {
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
	Month    string  `json:"month"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}
