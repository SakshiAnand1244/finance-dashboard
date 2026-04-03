package services

import (
	"context"
	"encoding/json"
	"finance-dashboard/internal/cache"
	"finance-dashboard/internal/config"
	"finance-dashboard/internal/models"
	"finance-dashboard/internal/repositories"
	"finance-dashboard/internal/utils"
	"finance-dashboard/internal/utils/constants"
	apperrors "finance-dashboard/internal/utils/errors"
	"log/slog"
)

// DashboardService provides aggregated financial analytics.
// All results are cached in Redis with configurable TTL. When any record is
// created, updated, or deleted, the RecordService calls InvalidateDashboardCache()
// to ensure the next request gets fresh data from MongoDB aggregation pipelines.
type DashboardService struct {
	recordRepo repositories.RecordRepository
	config     *config.Config
}

// NewDashboardService creates a dashboard service with cache TTL from config.
func NewDashboardService(recordRepo repositories.RecordRepository, cfg *config.Config) *DashboardService {
	return &DashboardService{recordRepo: recordRepo, config: cfg}
}

// GetSummary returns total income, total expenses, net balance, and record count.
// Reads from cache first; falls back to a MongoDB $group aggregation on cache miss.
func (s *DashboardService) GetSummary(ctx context.Context) (*models.DashboardSummary, apperrors.AppError) {
	if cp := cache.GetCacheProvider(); cp != nil {
		cached, _ := cp.Get(ctx, constants.CACHE_KEY_DASHBOARD_SUMMARY)
		if cached != "" {
			var summary models.DashboardSummary
			if err := json.Unmarshal([]byte(cached), &summary); err == nil {
				return &summary, nil
			}
		}
	}

	summary, appErr := s.recordRepo.GetSummary(ctx)
	if appErr != nil {
		return nil, appErr
	}

	if cp := cache.GetCacheProvider(); cp != nil {
		if setErr := cp.Set(ctx, constants.CACHE_KEY_DASHBOARD_SUMMARY, summary, s.config.CacheDashboardTTL); setErr != nil {
			slog.Warn("failed to cache dashboard summary", "error", setErr.Error())
		}
	}

	return summary, nil
}

// GetCategorySummary breaks down totals by category (e.g. food, salary).
// Optionally filtered by record type (income or expense).
func (s *DashboardService) GetCategorySummary(ctx context.Context, recordType string) ([]*models.CategorySummary, apperrors.AppError) {
	var rt constants.RecordType
	if recordType != "" {
		rt = constants.RecordType(recordType)
		if !utils.IsValidRecordType(rt) {
			return nil, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidRecordType, "Invalid record type filter. Allowed: income, expense")
		}
	}

	cacheKey := constants.CACHE_KEY_CATEGORY_PREFIX + "all"
	if rt != "" {
		cacheKey = constants.CACHE_KEY_CATEGORY_PREFIX + rt.String()
	}

	if cp := cache.GetCacheProvider(); cp != nil {
		cached, _ := cp.Get(ctx, cacheKey)
		if cached != "" {
			var categories []*models.CategorySummary
			if err := json.Unmarshal([]byte(cached), &categories); err == nil {
				return categories, nil
			}
		}
	}

	categories, appErr := s.recordRepo.GetCategorySummary(ctx, rt)
	if appErr != nil {
		return nil, appErr
	}

	if cp := cache.GetCacheProvider(); cp != nil {
		if setErr := cp.Set(ctx, cacheKey, categories, s.config.CacheDashboardTTL); setErr != nil {
			slog.Warn("failed to cache category summary", "error", setErr.Error())
		}
	}

	return categories, nil
}

// GetMonthlyTrends returns income/expense data grouped by year+month for the last 12 months.
func (s *DashboardService) GetMonthlyTrends(ctx context.Context) ([]*models.TrendData, apperrors.AppError) {
	if cp := cache.GetCacheProvider(); cp != nil {
		cached, _ := cp.Get(ctx, constants.CACHE_KEY_DASHBOARD_TRENDS)
		if cached != "" {
			var trends []*models.TrendData
			if err := json.Unmarshal([]byte(cached), &trends); err == nil {
				return trends, nil
			}
		}
	}

	trends, appErr := s.recordRepo.GetMonthlyTrends(ctx, constants.DASHBOARD_TREND_MONTHS)
	if appErr != nil {
		return nil, appErr
	}

	if cp := cache.GetCacheProvider(); cp != nil {
		if setErr := cp.Set(ctx, constants.CACHE_KEY_DASHBOARD_TRENDS, trends, s.config.CacheDashboardTTL); setErr != nil {
			slog.Warn("failed to cache monthly trends", "error", setErr.Error())
		}
	}

	return trends, nil
}

// GetRecentActivity returns the 10 most recent financial records for the dashboard feed.
func (s *DashboardService) GetRecentActivity(ctx context.Context) ([]*models.RecentActivity, apperrors.AppError) {
	if cp := cache.GetCacheProvider(); cp != nil {
		cached, _ := cp.Get(ctx, constants.CACHE_KEY_RECENT_ACTIVITY)
		if cached != "" {
			var activities []*models.RecentActivity
			if err := json.Unmarshal([]byte(cached), &activities); err == nil {
				return activities, nil
			}
		}
	}

	entities, appErr := s.recordRepo.GetRecentRecords(ctx, constants.DASHBOARD_RECENT_LIMIT)
	if appErr != nil {
		return nil, appErr
	}

	activities := make([]*models.RecentActivity, len(entities))
	for i, entity := range entities {
		activities[i] = &models.RecentActivity{
			ID:       entity.ID.Hex(),
			Amount:   entity.Amount,
			Type:     entity.Type,
			Category: entity.Category,
			Date:     entity.Date,
		}
	}

	if cp := cache.GetCacheProvider(); cp != nil {
		if setErr := cp.Set(ctx, constants.CACHE_KEY_RECENT_ACTIVITY, activities, s.config.CacheDashboardTTL); setErr != nil {
			slog.Warn("failed to cache recent activity", "error", setErr.Error())
		}
	}

	return activities, nil
}

// InvalidateDashboardCache deletes all cached dashboard data.
// Called by RecordService after any create, update, or delete operation.
func (s *DashboardService) InvalidateDashboardCache(ctx context.Context) {
	cp := cache.GetCacheProvider()
	if cp == nil {
		return
	}

	keys := []string{
		constants.CACHE_KEY_DASHBOARD_SUMMARY,
		constants.CACHE_KEY_DASHBOARD_TRENDS,
		constants.CACHE_KEY_RECENT_ACTIVITY,
		constants.CACHE_KEY_CATEGORY_PREFIX + "all",
		constants.CACHE_KEY_CATEGORY_PREFIX + constants.RecordTypeIncome.String(),
		constants.CACHE_KEY_CATEGORY_PREFIX + constants.RecordTypeExpense.String(),
	}

	if delErr := cp.Delete(ctx, keys...); delErr != nil {
		slog.Warn("failed to invalidate dashboard cache", "error", delErr.Error())
	}
}
