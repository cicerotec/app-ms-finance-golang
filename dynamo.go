package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/yourusername/finance-app/internal/models"
)

const tableName = "FinanceApp"

type DynamoRepository struct {
	client *dynamodb.Client
}

func NewDynamoRepository(client *dynamodb.Client) *DynamoRepository {
	return &DynamoRepository{client: client}
}

// ─── USER ────────────────────────────────────────────────────────────────────

func (r *DynamoRepository) CreateUser(ctx context.Context, user *models.User) error {
	user.PK = fmt.Sprintf("USER#%s", user.ID)
	user.SK = fmt.Sprintf("USER#%s", user.ID)

	item, err := attributevalue.MarshalMap(user)
	if err != nil {
		return fmt.Errorf("marshal user: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(PK)"),
	})
	return err
}

func (r *DynamoRepository) GetUserByID(ctx context.Context, userID string) (*models.User, error) {
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userID)},
			"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userID)},
		},
	})
	if err != nil {
		return nil, err
	}
	if result.Item == nil {
		return nil, fmt.Errorf("user not found")
	}

	var user models.User
	if err := attributevalue.UnmarshalMap(result.Item, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *DynamoRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(tableName),
		IndexName:              aws.String("EmailIndex"),
		KeyConditionExpression: aws.String("email = :email"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":email": &types.AttributeValueMemberS{Value: email},
		},
	})
	if err != nil {
		return nil, err
	}
	if len(result.Items) == 0 {
		return nil, fmt.Errorf("user not found")
	}

	var user models.User
	if err := attributevalue.UnmarshalMap(result.Items[0], &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// ─── TRANSACTION ─────────────────────────────────────────────────────────────

func (r *DynamoRepository) CreateTransaction(ctx context.Context, tx *models.Transaction) error {
	tx.PK = fmt.Sprintf("USER#%s", tx.UserID)
	tx.SK = fmt.Sprintf("TX#%s", tx.ID)

	item, err := attributevalue.MarshalMap(tx)
	if err != nil {
		return fmt.Errorf("marshal transaction: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(tableName),
		Item:      item,
	})
	return err
}

func (r *DynamoRepository) GetTransactionsByUser(ctx context.Context, userID string, limit int32) ([]models.Transaction, error) {
	input := &dynamodb.QueryInput{
		TableName:              aws.String(tableName),
		KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :sk_prefix)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk":        &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userID)},
			":sk_prefix": &types.AttributeValueMemberS{Value: "TX#"},
		},
		ScanIndexForward: aws.Bool(false),
	}
	if limit > 0 {
		input.Limit = aws.Int32(limit)
	}

	result, err := r.client.Query(ctx, input)
	if err != nil {
		return nil, err
	}

	var txs []models.Transaction
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &txs); err != nil {
		return nil, err
	}
	return txs, nil
}

func (r *DynamoRepository) GetTransactionByID(ctx context.Context, userID, txID string) (*models.Transaction, error) {
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userID)},
			"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("TX#%s", txID)},
		},
	})
	if err != nil {
		return nil, err
	}
	if result.Item == nil {
		return nil, fmt.Errorf("transaction not found")
	}

	var tx models.Transaction
	if err := attributevalue.UnmarshalMap(result.Item, &tx); err != nil {
		return nil, err
	}
	return &tx, nil
}

func (r *DynamoRepository) DeleteTransaction(ctx context.Context, userID, txID string) error {
	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userID)},
			"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("TX#%s", txID)},
		},
	})
	return err
}

// ─── INVESTMENT ──────────────────────────────────────────────────────────────

func (r *DynamoRepository) CreateInvestment(ctx context.Context, inv *models.Investment) error {
	inv.PK = fmt.Sprintf("USER#%s", inv.UserID)
	inv.SK = fmt.Sprintf("INV#%s", inv.ID)

	item, err := attributevalue.MarshalMap(inv)
	if err != nil {
		return fmt.Errorf("marshal investment: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(tableName),
		Item:      item,
	})
	return err
}

func (r *DynamoRepository) GetInvestmentsByUser(ctx context.Context, userID string) ([]models.Investment, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(tableName),
		KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :sk_prefix)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk":        &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userID)},
			":sk_prefix": &types.AttributeValueMemberS{Value: "INV#"},
		},
	})
	if err != nil {
		return nil, err
	}

	var invs []models.Investment
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &invs); err != nil {
		return nil, err
	}
	return invs, nil
}

func (r *DynamoRepository) UpdateInvestment(ctx context.Context, inv *models.Investment) error {
	inv.UpdatedAt = time.Now()
	item, err := attributevalue.MarshalMap(inv)
	if err != nil {
		return err
	}
	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(tableName),
		Item:      item,
	})
	return err
}

func (r *DynamoRepository) DeleteInvestment(ctx context.Context, userID, invID string) error {
	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userID)},
			"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("INV#%s", invID)},
		},
	})
	return err
}

// ─── GOAL ────────────────────────────────────────────────────────────────────

func (r *DynamoRepository) CreateGoal(ctx context.Context, goal *models.Goal) error {
	goal.PK = fmt.Sprintf("USER#%s", goal.UserID)
	goal.SK = fmt.Sprintf("GOAL#%s", goal.ID)

	item, err := attributevalue.MarshalMap(goal)
	if err != nil {
		return err
	}
	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(tableName),
		Item:      item,
	})
	return err
}

func (r *DynamoRepository) GetGoalsByUser(ctx context.Context, userID string) ([]models.Goal, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(tableName),
		KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :sk_prefix)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk":        &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userID)},
			":sk_prefix": &types.AttributeValueMemberS{Value: "GOAL#"},
		},
	})
	if err != nil {
		return nil, err
	}

	var goals []models.Goal
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &goals); err != nil {
		return nil, err
	}
	return goals, nil
}

func (r *DynamoRepository) UpdateGoal(ctx context.Context, goal *models.Goal) error {
	goal.UpdatedAt = time.Now()
	item, err := attributevalue.MarshalMap(goal)
	if err != nil {
		return err
	}
	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(tableName),
		Item:      item,
	})
	return err
}

// ─── BUDGET ──────────────────────────────────────────────────────────────────

func (r *DynamoRepository) CreateOrUpdateBudget(ctx context.Context, budget *models.Budget) error {
	budget.PK = fmt.Sprintf("USER#%s", budget.UserID)
	budget.SK = fmt.Sprintf("BUDGET#%s#%s", budget.Month, budget.Category)

	item, err := attributevalue.MarshalMap(budget)
	if err != nil {
		return err
	}
	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(tableName),
		Item:      item,
	})
	return err
}

func (r *DynamoRepository) GetBudgetsByUserAndMonth(ctx context.Context, userID, month string) ([]models.Budget, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(tableName),
		KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :sk_prefix)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk":        &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userID)},
			":sk_prefix": &types.AttributeValueMemberS{Value: fmt.Sprintf("BUDGET#%s", month)},
		},
	})
	if err != nil {
		return nil, err
	}

	var budgets []models.Budget
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &budgets); err != nil {
		return nil, err
	}
	return budgets, nil
}
