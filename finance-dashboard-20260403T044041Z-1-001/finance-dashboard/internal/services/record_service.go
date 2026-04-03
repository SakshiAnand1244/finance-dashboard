package services

import (
	"context"
	"finance-dashboard/internal/models"
	"finance-dashboard/internal/repositories"
	"finance-dashboard/internal/utils/constants"
	apperrors "finance-dashboard/internal/utils/errors"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// RecordService manages financial records (income/expense transactions).
// On every create, update, or delete it invalidates the dashboard cache
// so the next dashboard request gets fresh aggregation data.
type RecordService struct {
	recordRepo       repositories.RecordRepository
	dashboardService *DashboardService
}

// NewRecordService wires up the record service. The dashboardService reference
// is needed so we can invalidate cached aggregations when records change.
func NewRecordService(recordRepo repositories.RecordRepository, dashboardService *DashboardService) *RecordService {
	return &RecordService{recordRepo: recordRepo, dashboardService: dashboardService}
}

// CreateRecord validates input, parses the date, creates the record in MongoDB,
// and invalidates the dashboard cache.
func (s *RecordService) CreateRecord(ctx context.Context, req *models.CreateRecordRequest, createdBy string) (*models.Record, apperrors.AppError) {
	date, err := time.Parse(constants.DATE_FORMAT, req.Date)
	if err != nil {
		return nil, apperrors.ValidationErrorWithCodeMsg(apperrors.RecordValidationError, "Invalid date format, expected YYYY-MM-DD")
	}

	createRecord := &models.CreateRecord{
		Amount:      req.Amount,
		Type:        constants.RecordType(req.Type),
		Category:    constants.RecordCategory(req.Category),
		Date:        date,
		Description: req.Description,
		Tags:        req.Tags,
		CreatedBy:   createdBy,
	}

	entity := createRecord.ToRecordEntity()
	if appErr := s.recordRepo.Create(ctx, entity); appErr != nil {
		return nil, appErr
	}

	s.dashboardService.InvalidateDashboardCache(ctx)
	return entity.ToRecord(), nil
}

// GetRecordByID fetches a single record by its MongoDB ObjectID.
func (s *RecordService) GetRecordByID(ctx context.Context, id string) (*models.Record, apperrors.AppError) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidPathParam, "Invalid record ID format")
	}

	entity, appErr := s.recordRepo.GetByID(ctx, objectID)
	if appErr != nil {
		return nil, appErr
	}

	return entity.ToRecord(), nil
}

// GetRecords returns a paginated, filterable, sortable list of financial records.
// Supports filtering by type, category, date range, and full-text search.
func (s *RecordService) GetRecords(ctx context.Context, req *models.FetchRecordsRequest) ([]*models.Record, int64, apperrors.AppError) {
	params := &models.InternalFetchRecords{
		Page:    req.Page,
		PerPage: req.PerPage,
		Search:  req.Search,
	}

	if req.Type != "" {
		params.Type = constants.RecordType(req.Type)
	}
	if req.Category != "" {
		params.Category = constants.RecordCategory(req.Category)
	}
	if req.DateFrom != "" {
		t, err := time.Parse(constants.DATE_FORMAT, req.DateFrom)
		if err != nil {
			return nil, 0, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidQueryParam, "Invalid date_from format, expected YYYY-MM-DD")
		}
		params.DateFrom = &t
	}
	if req.DateTo != "" {
		t, err := time.Parse(constants.DATE_FORMAT, req.DateTo)
		if err != nil {
			return nil, 0, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidQueryParam, "Invalid date_to format, expected YYYY-MM-DD")
		}
		// Set to end of day
		endOfDay := t.Add(24*time.Hour - time.Nanosecond)
		params.DateTo = &endOfDay
	}

	// Validate and set sort
	switch req.SortBy {
	case constants.SORT_BY_DATE, constants.SORT_BY_AMOUNT, constants.SORT_BY_CREATED_AT:
		params.SortBy = req.SortBy
	case "":
		params.SortBy = constants.SORT_BY_DATE
	default:
		return nil, 0, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidQueryParam, "Invalid sort_by field. Allowed: date, amount, created_at")
	}

	switch req.SortDir {
	case constants.SORT_ASC:
		params.SortDir = 1
	case constants.SORT_DESC, "":
		params.SortDir = -1
	default:
		return nil, 0, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidQueryParam, "Invalid sort_dir. Allowed: asc, desc")
	}

	entities, total, appErr := s.recordRepo.GetAll(ctx, params)
	if appErr != nil {
		return nil, 0, appErr
	}

	records := make([]*models.Record, len(entities))
	for i, entity := range entities {
		records[i] = entity.ToRecord()
	}

	return records, total, nil
}

// UpdateRecord applies partial updates to a record. Only non-nil fields are changed.
// Invalidates the dashboard cache after a successful update.
func (s *RecordService) UpdateRecord(ctx context.Context, req *models.UpdateRecord) (*models.Record, apperrors.AppError) {
	objectID, err := primitive.ObjectIDFromHex(req.RecordID)
	if err != nil {
		return nil, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidPathParam, "Invalid record ID format")
	}

	// Verify record exists
	_, appErr := s.recordRepo.GetByID(ctx, objectID)
	if appErr != nil {
		return nil, appErr
	}

	updateFields := map[string]interface{}{
		"updated_at": time.Now().UTC(),
		"updated_by": req.UpdatedBy,
	}

	if req.Amount != nil {
		updateFields["amount"] = *req.Amount
	}
	if req.Type != nil {
		updateFields["type"] = *req.Type
	}
	if req.Category != nil {
		updateFields["category"] = *req.Category
	}
	if req.Date != nil {
		updateFields["date"] = *req.Date
	}
	if req.Description != nil {
		updateFields["description"] = *req.Description
	}
	if req.Tags != nil {
		updateFields["tags"] = *req.Tags
	}

	updatedEntity, appErr := s.recordRepo.Update(ctx, objectID, updateFields)
	if appErr != nil {
		return nil, appErr
	}

	s.dashboardService.InvalidateDashboardCache(ctx)
	return updatedEntity.ToRecord(), nil
}

// DeleteRecord performs a soft delete (sets deleted_at timestamp).
// The record stays in MongoDB for audit purposes but is excluded from all queries.
func (s *RecordService) DeleteRecord(ctx context.Context, id string, deletedBy string) apperrors.AppError {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidPathParam, "Invalid record ID format")
	}

	appErr := s.recordRepo.SoftDelete(ctx, objectID, deletedBy)
	if appErr != nil {
		slog.Error("failed to delete record", "id", id, "error", appErr.Error())
		return appErr
	}

	s.dashboardService.InvalidateDashboardCache(ctx)
	return nil
}
