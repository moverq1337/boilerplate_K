package usecase

import (
	"context"
	"log/slog"
	"time"

	"github.com/crm-boilerplate/backend/internal/domain"
)

const (
	DashboardCacheKey = "crm:analytics:dashboard"
	dashboardCacheTTL = 30 * time.Second
)

type AnalyticsUseCase struct {
	repo   domain.AnalyticsRepository
	cache  domain.CachePort
	logger *slog.Logger
}

func NewAnalyticsUseCase(repo domain.AnalyticsRepository, cache domain.CachePort, logger *slog.Logger) *AnalyticsUseCase {
	return &AnalyticsUseCase{
		repo:   repo,
		cache:  cache,
		logger: logger,
	}
}

func (uc *AnalyticsUseCase) GetDashboard(ctx context.Context) (*domain.DashboardAnalytics, error) {
	if uc.cache != nil {
		var cached domain.DashboardAnalytics
		if hit, err := uc.cache.GetJSON(ctx, DashboardCacheKey, &cached); err == nil && hit {
			return &cached, nil
		}
	}

	stats, err := uc.repo.GetDashboardStats(ctx)
	if err != nil {
		return nil, err
	}

	if uc.cache != nil {
		if err := uc.cache.SetJSON(ctx, DashboardCacheKey, stats, dashboardCacheTTL); err != nil && uc.logger != nil {
			uc.logger.Warn("failed to cache dashboard stats", "error", err)
		}
	}

	return stats, nil
}

func invalidateDashboardCache(ctx context.Context, cache domain.CachePort, logger *slog.Logger) {
	if cache == nil {
		return
	}
	if err := cache.Delete(ctx, DashboardCacheKey); err != nil && logger != nil {
		logger.Warn("failed to invalidate dashboard cache", "error", err)
	}
}
