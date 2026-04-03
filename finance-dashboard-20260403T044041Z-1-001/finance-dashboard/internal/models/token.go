package models

import (
	"finance-dashboard/internal/utils/constants"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ===== Refresh Token Entity =====

// RefreshTokenEntity is stored in the "refresh_tokens" collection with a TTL index
// on expires_at so MongoDB automatically cleans up expired tokens.
type RefreshTokenEntity struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	Token     string             `bson:"token"`
	UserID    primitive.ObjectID `bson:"user_id"`
	ExpiresAt time.Time          `bson:"expires_at"`
	CreatedAt time.Time          `bson:"created_at"`
}

// ===== JWT Claims =====

// JWTClaims are the fields we embed inside every access token.
// When the auth middleware validates a token, it extracts these and
// puts them into RequestData for downstream handlers to use.
type JWTClaims struct {
	UserID string         `json:"user_id"`
	Email  string         `json:"email"`
	Role   constants.Role `json:"role"`
}

// ===== Request Data (populated by auth middleware) =====

// RequestData lives in the Gin context after the auth middleware runs.
// Every protected handler reads this to know who's making the request.
type RequestData struct {
	UserID string         `json:"user_id"`
	Email  string         `json:"email"`
	Role   constants.Role `json:"role"`
}

func NewRequestData(userID, email string, role constants.Role) *RequestData {
	return &RequestData{
		UserID: userID,
		Email:  email,
		Role:   role,
	}
}

// ===== Dashboard Response Models =====

// DashboardSummary is the top-level financial overview: income, expenses, and balance.
type DashboardSummary struct {
	TotalIncome  float64 `json:"total_income"`
	TotalExpense float64 `json:"total_expense"`
	NetBalance   float64 `json:"net_balance"`
	RecordCount  int64   `json:"record_count"`
}

// CategorySummary shows how much was spent/earned per category (e.g. "food": $1200).
type CategorySummary struct {
	Category    string  `json:"category" bson:"_id"`
	TotalAmount float64 `json:"total_amount" bson:"total_amount"`
	Count       int64   `json:"count" bson:"count"`
}

// TrendData represents one data point in monthly income/expense trends.
type TrendData struct {
	Year         int     `json:"year" bson:"year"`
	Month        int     `json:"month,omitempty" bson:"month,omitempty"`
	Week         int     `json:"week,omitempty" bson:"week,omitempty"`
	TotalIncome  float64 `json:"total_income" bson:"total_income"`
	TotalExpense float64 `json:"total_expense" bson:"total_expense"`
	NetBalance   float64 `json:"net_balance" bson:"net_balance"`
	Count        int64   `json:"count" bson:"count"`
}

// RecentActivity is a lightweight view of a financial record for the dashboard feed.
type RecentActivity struct {
	ID       string                   `json:"id"`
	Amount   float64                  `json:"amount"`
	Type     constants.RecordType     `json:"type"`
	Category constants.RecordCategory `json:"category"`
	Date     time.Time                `json:"date"`
}
