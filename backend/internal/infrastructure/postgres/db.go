package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	gormpg "gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func NewDB(dsn string, env string) (*gorm.DB, error) {
	logLevel := gormlogger.Warn
	if env == "development" {
		logLevel = gormlogger.Info
	}

	db, err := gorm.Open(gormpg.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	return db, nil
}

func Ping(ctx context.Context, db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&UserModel{},
		&CompanyModel{},
		&ContactModel{},
		&PipelineStageModel{},
		&DealModel{},
		&TaskModel{},
		&ActivityModel{},
		&PaymentModel{},
	); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}

	return EnsureDefaultStages(db)
}

func EnsureDefaultStages(db *gorm.DB) error {
	var count int64
	if err := db.Model(&PipelineStageModel{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	stages := []PipelineStageModel{
		{ID: uuid.New(), Name: "Новый лид", Slug: "lead", Position: 1, Color: "#64748b", Probability: 10},
		{ID: uuid.New(), Name: "Квалификация", Slug: "qualified", Position: 2, Color: "#3b82f6", Probability: 30},
		{ID: uuid.New(), Name: "КП отправлено", Slug: "proposal", Position: 3, Color: "#8b5cf6", Probability: 60},
		{ID: uuid.New(), Name: "Переговоры", Slug: "negotiation", Position: 4, Color: "#f59e0b", Probability: 80},
		{ID: uuid.New(), Name: "Успешно", Slug: "won", Position: 5, Color: "#10b981", Probability: 100, IsWon: true},
		{ID: uuid.New(), Name: "Проигрыш", Slug: "lost", Position: 6, Color: "#ef4444", Probability: 0, IsLost: true},
	}

	return db.Create(&stages).Error
}
