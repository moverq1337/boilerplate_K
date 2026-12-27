package domain

import "github.com/google/uuid"

type StageMetric struct {
	StageID     uuid.UUID `json:"stage_id"`
	StageName   string    `json:"stage_name"`
	Slug        string    `json:"slug"`
	Color       string    `json:"color"`
	Position    int       `json:"position"`
	DealsCount  int64     `json:"deals_count"`
	TotalAmount float64   `json:"total_amount"`
}

type DashboardAnalytics struct {
	TotalDeals       int64         `json:"total_deals"`
	OpenDeals        int64         `json:"open_deals"`
	WonDeals         int64         `json:"won_deals"`
	LostDeals        int64         `json:"lost_deals"`
	PipelineValue    float64       `json:"pipeline_value"`
	WonRevenue       float64       `json:"won_revenue"`
	ConversionRate   float64       `json:"conversion_rate"`
	TotalCompanies   int64         `json:"total_companies"`
	TotalContacts    int64         `json:"total_contacts"`
	OpenTasks        int64         `json:"open_tasks"`
	OverdueTasks     int64         `json:"overdue_tasks"`
	Funnel           []StageMetric `json:"funnel"`
	RecentActivities []Activity    `json:"recent_activities"`
	UpcomingTasks    []Task        `json:"upcoming_tasks"`
}
