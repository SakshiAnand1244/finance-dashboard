package models

import (
	"finance-dashboard/internal/utils/constants"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ===== Entity (MongoDB document) =====

// RecordEntity maps to a document in the "records" MongoDB collection.
// Represents a single financial transaction (income or expense).
type RecordEntity struct {
	ID          primitive.ObjectID       `bson:"_id,omitempty"`
	Amount      float64                  `bson:"amount"`
	Type        constants.RecordType     `bson:"type"`
	Category    constants.RecordCategory `bson:"category"`
	Date        time.Time                `bson:"date"`
	Description string                   `bson:"description"`
	Tags        []string                 `bson:"tags,omitempty"`
	CreatedAt   time.Time                `bson:"created_at"`
	UpdatedAt   time.Time                `bson:"updated_at"`
	CreatedBy   string                   `bson:"created_by"`
	UpdatedBy   string                   `bson:"updated_by"`
	DeletedAt   *time.Time               `bson:"deleted_at,omitempty"`
}

// ===== Domain Model =====

// Record is the clean domain model used in the service and handler layers.
type Record struct {
	ID          primitive.ObjectID
	Amount      float64
	Type        constants.RecordType
	Category    constants.RecordCategory
	Date        time.Time
	Description string
	Tags        []string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CreatedBy   string
	UpdatedBy   string
	DeletedAt   *time.Time
}

// ===== Converters =====

// ToRecord converts a DB entity into the domain model.
func (e *RecordEntity) ToRecord() *Record {
	return &Record{
		ID:          e.ID,
		Amount:      e.Amount,
		Type:        e.Type,
		Category:    e.Category,
		Date:        e.Date,
		Description: e.Description,
		Tags:        e.Tags,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
		CreatedBy:   e.CreatedBy,
		UpdatedBy:   e.UpdatedBy,
		DeletedAt:   e.DeletedAt,
	}
}

// ToRecordResponse maps the domain model to the JSON output sent to the client.
func (r *Record) ToRecordResponse() *RecordResponse {
	return &RecordResponse{
		ID:          r.ID.Hex(),
		Amount:      r.Amount,
		Type:        r.Type,
		Category:    r.Category,
		Date:        r.Date,
		Description: r.Description,
		Tags:        r.Tags,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
		CreatedBy:   r.CreatedBy,
	}
}

// ToRecordEntity converts a create command into a MongoDB-ready document.
func (c *CreateRecord) ToRecordEntity() *RecordEntity {
	now := time.Now().UTC()
	return &RecordEntity{
		ID:          primitive.NewObjectID(),
		Amount:      c.Amount,
		Type:        c.Type,
		Category:    c.Category,
		Date:        c.Date,
		Description: c.Description,
		Tags:        c.Tags,
		CreatedAt:   now,
		UpdatedAt:   now,
		CreatedBy:   c.CreatedBy,
		UpdatedBy:   c.CreatedBy,
	}
}

// ===== Request DTOs =====

// CreateRecordRequest is the JSON body for POST /api/v1/records.
type CreateRecordRequest struct {
	Amount      float64  `json:"amount" validate:"required,gt=0"`
	Type        string   `json:"type" validate:"required,record_type"`
	Category    string   `json:"category" validate:"required,record_category"`
	Date        string   `json:"date" validate:"required,datetime=2006-01-02"`
	Description string   `json:"description" validate:"max=500"`
	Tags        []string `json:"tags,omitempty" validate:"omitempty,max=10,dive,max=50"`
}

// UpdateRecordRequest allows partial updates — only non-nil fields get applied.
type UpdateRecordRequest struct {
	Amount      *float64  `json:"amount,omitempty" validate:"omitempty,gt=0"`
	Type        *string   `json:"type,omitempty" validate:"omitempty,record_type"`
	Category    *string   `json:"category,omitempty" validate:"omitempty,record_category"`
	Date        *string   `json:"date,omitempty" validate:"omitempty,datetime=2006-01-02"`
	Description *string   `json:"description,omitempty" validate:"omitempty,max=500"`
	Tags        *[]string `json:"tags,omitempty" validate:"omitempty,max=10,dive,max=50"`
}

// ===== Internal Command Objects =====

// CreateRecord is the validated internal representation before DB insert.
type CreateRecord struct {
	Amount      float64
	Type        constants.RecordType
	Category    constants.RecordCategory
	Date        time.Time
	Description string
	Tags        []string
	CreatedBy   string
}

// UpdateRecord carries fields to update. Nil pointer = skip that field.
type UpdateRecord struct {
	RecordID    string
	Amount      *float64
	Type        *constants.RecordType
	Category    *constants.RecordCategory
	Date        *time.Time
	Description *string
	Tags        *[]string
	UpdatedBy   string
}

// ===== Response DTOs =====

// RecordResponse is the JSON shape returned to the client for financial records.
type RecordResponse struct {
	ID          string                   `json:"id"`
	Amount      float64                  `json:"amount"`
	Type        constants.RecordType     `json:"type"`
	Category    constants.RecordCategory `json:"category"`
	Date        time.Time                `json:"date"`
	Description string                   `json:"description"`
	Tags        []string                 `json:"tags,omitempty"`
	CreatedAt   time.Time                `json:"created_at"`
	UpdatedAt   time.Time                `json:"updated_at"`
	CreatedBy   string                   `json:"created_by"`
}

// ===== Fetch/Filter Params =====

// FetchRecordsRequest captures all query parameters for GET /api/v1/records.
// Supports filtering by type, category, date range, full-text search, and sorting.
type FetchRecordsRequest struct {
	Page     int    `form:"page"`
	PerPage  int    `form:"per_page"`
	Type     string `form:"type"`
	Category string `form:"category"`
	DateFrom string `form:"date_from"`
	DateTo   string `form:"date_to"`
	Search   string `form:"search"`
	SortBy   string `form:"sort_by"`
	SortDir  string `form:"sort_dir"`
}

// InternalFetchRecords is the service-layer representation with parsed/validated types.
type InternalFetchRecords struct {
	Page     int
	PerPage  int
	Type     constants.RecordType
	Category constants.RecordCategory
	DateFrom *time.Time
	DateTo   *time.Time
	Search   string
	SortBy   string
	SortDir  int
}
