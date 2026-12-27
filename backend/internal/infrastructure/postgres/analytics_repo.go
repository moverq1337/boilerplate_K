package postgres

import (
	"context"
	"math"
	"time"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AnalyticsRepository struct {
	db *gorm.DB
}

func NewAnalyticsRepository(db *gorm.DB) *AnalyticsRepository {
	return &AnalyticsRepository{db: db}
}

func (r *AnalyticsRepository) GetDashboardStats(ctx context.Context) (*domain.DashboardAnalytics, error) {
	stats := &domain.DashboardAnalytics{
		Funnel:           make([]domain.StageMetric, 0),
		RecentActivities: make([]domain.Activity, 0),
		UpcomingTasks:    make([]domain.Task, 0),
	}

	type dealAgg struct {
		Status string
		Count  int64
		Amount float64
	}
	var dealRows []dealAgg
	if err := r.db.WithContext(ctx).Model(&DealModel{}).
		Select("status, COUNT(*) AS count, COALESCE(SUM(amount), 0) AS amount").
		Group("status").
		Scan(&dealRows).Error; err != nil {
		return nil, err
	}

	for _, row := range dealRows {
		stats.TotalDeals += row.Count
		switch domain.DealStatus(row.Status) {
		case domain.DealStatusOpen:
			stats.OpenDeals = row.Count
			stats.PipelineValue = row.Amount
		case domain.DealStatusWon:
			stats.WonDeals = row.Count
			stats.WonRevenue = row.Amount
		case domain.DealStatusLost:
			stats.LostDeals = row.Count
		}
	}

	if closed := stats.WonDeals + stats.LostDeals; closed > 0 {
		stats.ConversionRate = math.Round((float64(stats.WonDeals)/float64(closed))*1000) / 10
	}

	if err := r.db.WithContext(ctx).Model(&CompanyModel{}).Count(&stats.TotalCompanies).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Model(&ContactModel{}).Count(&stats.TotalContacts).Error; err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	if err := r.db.WithContext(ctx).Model(&TaskModel{}).
		Where("status <> ?", string(domain.TaskStatusDone)).
		Count(&stats.OpenTasks).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Model(&TaskModel{}).
		Where("status <> ? AND due_date IS NOT NULL AND due_date < ?", string(domain.TaskStatusDone), now).
		Count(&stats.OverdueTasks).Error; err != nil {
		return nil, err
	}

	// Funnel metrics per stage.
	var stages []PipelineStageModel
	if err := r.db.WithContext(ctx).Order("position ASC").Find(&stages).Error; err != nil {
		return nil, err
	}

	type stageAgg struct {
		StageID uuid.UUID
		Count   int64
		Amount  float64
	}
	var stageRows []stageAgg
	if err := r.db.WithContext(ctx).Model(&DealModel{}).
		Select("stage_id, COUNT(*) AS count, COALESCE(SUM(amount), 0) AS amount").
		Group("stage_id").
		Scan(&stageRows).Error; err != nil {
		return nil, err
	}
	aggByStage := make(map[uuid.UUID]stageAgg, len(stageRows))
	for _, sr := range stageRows {
		aggByStage[sr.StageID] = sr
	}

	for _, st := range stages {
		agg := aggByStage[st.ID]
		stats.Funnel = append(stats.Funnel, domain.StageMetric{
			StageID:     st.ID,
			StageName:   st.Name,
			Slug:        st.Slug,
			Color:       st.Color,
			Position:    st.Position,
			DealsCount:  agg.Count,
			TotalAmount: agg.Amount,
		})
	}

	var recentActivities []ActivityModel
	if err := r.db.WithContext(ctx).Preload("Author").Order("created_at DESC").Limit(8).Find(&recentActivities).Error; err != nil {
		return nil, err
	}
	for _, a := range recentActivities {
		stats.RecentActivities = append(stats.RecentActivities, a.ToDomain())
	}

	var upcomingTasks []TaskModel
	if err := r.db.WithContext(ctx).
		Preload("Assignee").
		Where("status <> ?", string(domain.TaskStatusDone)).
		Order("due_date ASC NULLS LAST, created_at DESC").
		Limit(6).
		Find(&upcomingTasks).Error; err != nil {
		return nil, err
	}
	for _, t := range upcomingTasks {
		stats.UpcomingTasks = append(stats.UpcomingTasks, t.ToDomain())
	}

	return stats, nil
}
