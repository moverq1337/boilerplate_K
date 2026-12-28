package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/crm-boilerplate/backend/internal/config"
	httpdelivery "github.com/crm-boilerplate/backend/internal/delivery/http"
	"github.com/crm-boilerplate/backend/internal/delivery/http/handler"
	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/crm-boilerplate/backend/internal/infrastructure/kafka"
	"github.com/crm-boilerplate/backend/internal/infrastructure/logger"
	"github.com/crm-boilerplate/backend/internal/infrastructure/postgres"
	redisinfra "github.com/crm-boilerplate/backend/internal/infrastructure/redis"
	"github.com/crm-boilerplate/backend/internal/infrastructure/security"
	smtpinfra "github.com/crm-boilerplate/backend/internal/infrastructure/smtp"
	"github.com/crm-boilerplate/backend/internal/infrastructure/yookassa"
	"github.com/crm-boilerplate/backend/internal/usecase"
	"github.com/google/uuid"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	log := logger.New(cfg.AppEnv, cfg.LogLevel)
	log.Info("starting CRM API", "env", cfg.AppEnv, "port", cfg.AppPort)

	// 1. PostgreSQL + GORM
	db, err := postgres.NewDB(cfg.DatabaseURL, cfg.AppEnv)
	if err != nil {
		log.Error("postgres connection failed", "error", err)
		os.Exit(1)
	}
	if cfg.AutoMigrate {
		if err := postgres.Migrate(db); err != nil {
			log.Error("database migration failed", "error", err)
			os.Exit(1)
		}
		log.Info("database schema synchronized")
	}

	hasher := security.NewBcryptHasher()
	if cfg.SeedOnStartup {
		seeded, err := postgres.SeedDemoData(context.Background(), db, hasher)
		if err != nil {
			log.Error("demo data seed failed", "error", err)
			os.Exit(1)
		}
		if seeded {
			log.Info("demo CRM data seeded", "admin", "admin@crm.local")
		}
	}

	// 2. Redis
	redisClient := redisinfra.NewClient(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	defer func() { _ = redisClient.Close() }()
	pingCtx, pingCancel := context.WithTimeout(context.Background(), 3*time.Second)
	if err := redisClient.Ping(pingCtx); err != nil {
		log.Warn("redis ping failed at startup; will keep retrying on demand", "error", err)
	} else {
		log.Info("redis connected", "addr", cfg.RedisAddr)
	}
	pingCancel()

	// 3. Kafka Producer
	var publisher domain.EventPublisher = kafka.NoopPublisher{}
	var kafkaProducer *kafka.Producer
	if cfg.KafkaEnabled && len(cfg.KafkaBrokers) > 0 {
		kafkaProducer = kafka.NewProducer(cfg.KafkaBrokers, log)
		publisher = kafkaProducer
		defer func() { _ = kafkaProducer.Close() }()
		log.Info("kafka producer initialized", "brokers", cfg.KafkaBrokers)
	}

	// 4. External Integrations: SMTP & YooKassa
	var mailer domain.EmailSender = smtpinfra.NewLogOnlyMailer(log)
	if cfg.SMTPEnabled {
		mailer = smtpinfra.NewMailer(smtpinfra.Config{
			Host:     cfg.SMTPHost,
			Port:     cfg.SMTPPort,
			Username: cfg.SMTPUsername,
			Password: cfg.SMTPPassword,
			From:     cfg.SMTPFrom,
			UseTLS:   cfg.SMTPUseTLS,
		}, log)
		log.Info("smtp mailer enabled", "host", cfg.SMTPHost, "port", cfg.SMTPPort)
	} else {
		log.Info("smtp mailer running in log-only mode (set SMTP_ENABLED=true to send real emails)")
	}

	var paymentGateway domain.PaymentGateway = yookassa.NewMockClient()
	if cfg.YooKassaMode == "live" && cfg.YooKassaShopID != "" && cfg.YooKassaSecretKey != "" {
		paymentGateway = yookassa.NewClient(cfg.YooKassaAPIURL, cfg.YooKassaShopID, cfg.YooKassaSecretKey)
		log.Info("yookassa gateway initialized in LIVE mode", "shop_id", cfg.YooKassaShopID)
	} else {
		log.Info("yookassa gateway initialized in MOCK mode")
	}

	if cfg.S3Enabled {
		log.Info("s3/minio object storage configured", "endpoint", cfg.S3Endpoint, "bucket", cfg.S3Bucket, "region", cfg.S3Region)
	}

	// 5. Repositories & Security
	tokenManager := security.NewJWTManager(cfg.JWTAccessSecret, cfg.JWTRefreshSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL)
	userRepo := postgres.NewUserRepository(db)
	companyRepo := postgres.NewCompanyRepository(db)
	contactRepo := postgres.NewContactRepository(db)
	dealRepo := postgres.NewDealRepository(db)
	taskRepo := postgres.NewTaskRepository(db)
	activityRepo := postgres.NewActivityRepository(db)
	analyticsRepo := postgres.NewAnalyticsRepository(db)
	paymentRepo := postgres.NewPaymentRepository(db)

	// 6. UseCases
	authUC := usecase.NewAuthUseCase(userRepo, tokenManager, redisClient, hasher)
	companyUC := usecase.NewCompanyUseCase(companyRepo, activityRepo, redisClient, publisher, cfg.KafkaTopicEvents, log)
	contactUC := usecase.NewContactUseCase(contactRepo, companyRepo, activityRepo, redisClient, publisher, cfg.KafkaTopicEvents, log)
	dealUC := usecase.NewDealUseCase(dealRepo, activityRepo, redisClient, publisher, cfg.KafkaTopicEvents, log)
	taskUC := usecase.NewTaskUseCase(taskRepo, redisClient, publisher, cfg.KafkaTopicEvents, cfg.KafkaTopicRemind, log)
	activityUC := usecase.NewActivityUseCase(activityRepo, redisClient, log)
	analyticsUC := usecase.NewAnalyticsUseCase(analyticsRepo, redisClient, log)
	notificationUC := usecase.NewNotificationUseCase(mailer, activityRepo, userRepo, log)
	paymentUC := usecase.NewPaymentUseCase(
		paymentRepo,
		dealRepo,
		contactRepo,
		activityRepo,
		paymentGateway,
		notificationUC,
		publisher,
		cfg.KafkaTopicEvents,
		cfg.YooKassaReturnURL,
		log,
	)

	// 7. Background Workers (Kafka consumer + Reminder dispatcher)
	bgCtx, bgCancel := context.WithCancel(context.Background())
	defer bgCancel()

	if cfg.KafkaEnabled && len(cfg.KafkaBrokers) > 0 {
		consumer := kafka.NewConsumer(
			cfg.KafkaBrokers,
			cfg.KafkaConsumerGroup,
			[]string{cfg.KafkaTopicEvents, cfg.KafkaTopicRemind},
			log,
			func(ctx context.Context, topic string, evt domain.DomainEvent) error {
				log.Info("processed kafka domain event",
					"topic", topic,
					"event_id", evt.ID,
					"event_type", evt.Type,
					"entity_type", evt.EntityType,
					"entity_id", evt.EntityID,
				)
				if evt.Type == domain.EventTaskReminderDue {
					title, _ := evt.Payload["title"].(string)
					if assigneeStr, ok := evt.Payload["assignee_id"].(string); ok {
						if assigneeID, err := uuid.Parse(assigneeStr); err == nil {
							if err := notificationUC.SendTaskReminder(ctx, assigneeID, title); err != nil {
								log.Warn("failed to send task reminder email", "error", err)
							}
						}
					}
				}
				return nil
			},
		)
		consumer.Start(bgCtx)
	}

	go func() {
		ticker := time.NewTicker(60 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-bgCtx.Done():
				return
			case now := <-ticker.C:
				dispatched, err := taskUC.DispatchDueReminders(bgCtx, now.UTC())
				if err != nil {
					log.Warn("reminder dispatcher error", "error", err)
				} else if dispatched > 0 {
					log.Info("dispatched due task reminders", "count", dispatched)
				}
			}
		}
	}()

	// 8. Gin HTTP Server
	router := httpdelivery.NewRouter(httpdelivery.RouterDeps{
		Env:                cfg.AppEnv,
		SwaggerEnabled:     cfg.SwaggerEnabled,
		CORSAllowedOrigins: cfg.CORSAllowedOrigins,
		Logger:             log,
		Tokens:             tokenManager,
		Health: handler.NewHealthHandler(
			func(ctx context.Context) error { return postgres.Ping(ctx, db) },
			redisClient.Ping,
		),
		Auth:          handler.NewAuthHandler(authUC),
		Companies:     handler.NewCompanyHandler(companyUC),
		Contacts:      handler.NewContactHandler(contactUC),
		Deals:         handler.NewDealHandler(dealUC),
		Tasks:         handler.NewTaskHandler(taskUC),
		Activities:    handler.NewActivityHandler(activityUC),
		Analytics:     handler.NewAnalyticsHandler(analyticsUC),
		Payments:      handler.NewPaymentHandler(paymentUC, cfg.YooKassaWebhookSecret),
		Notifications: handler.NewNotificationHandler(notificationUC),
	})

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Info("shutting down CRM API", "signal", sig.String())

	bgCancel()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", "error", err)
	}
	log.Info("CRM API stopped cleanly")
}
