package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv             string
	AppPort            string
	LogLevel           string
	AutoMigrate        bool
	SeedOnStartup      bool
	SwaggerEnabled     bool
	DatabaseURL        string
	RedisAddr          string
	RedisPassword      string
	RedisDB            int
	KafkaEnabled       bool
	KafkaBrokers       []string
	KafkaTopicEvents   string
	KafkaTopicRemind   string
	KafkaConsumerGroup string
	JWTAccessSecret    string
	JWTRefreshSecret   string
	JWTAccessTTL       time.Duration
	JWTRefreshTTL      time.Duration
	CORSAllowedOrigins []string

	// YooKassa integration
	YooKassaMode          string // "mock" or "live"
	YooKassaAPIURL        string
	YooKassaShopID        string
	YooKassaSecretKey     string
	YooKassaReturnURL     string
	YooKassaWebhookSecret string

	// SMTP integration
	SMTPEnabled  bool
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     string
	SMTPUseTLS   bool

	// S3 / MinIO object storage
	S3Enabled   bool
	S3Endpoint  string
	S3PublicURL string
	S3AccessKey string
	S3SecretKey string
	S3Bucket    string
	S3Region    string
	S3UseSSL    bool
}

func Load() (*Config, error) {
	accessTTL, err := time.ParseDuration(getEnv("JWT_ACCESS_TTL", "15m"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_ACCESS_TTL: %w", err)
	}
	refreshTTL, err := time.ParseDuration(getEnv("JWT_REFRESH_TTL", "168h"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_REFRESH_TTL: %w", err)
	}

	cfg := &Config{
		AppEnv:                getEnv("APP_ENV", "development"),
		AppPort:               getEnv("APP_PORT", "8080"),
		LogLevel:              getEnv("LOG_LEVEL", "info"),
		AutoMigrate:           getEnvBool("AUTO_MIGRATE", true),
		SeedOnStartup:         getEnvBool("SEED_ON_STARTUP", false),
		SwaggerEnabled:        getEnvBool("SWAGGER_ENABLED", true),
		DatabaseURL:           getEnv("DATABASE_URL", "postgres://crm:crm_secret@localhost:5432/crm_db?sslmode=disable"),
		RedisAddr:             getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:         getEnv("REDIS_PASSWORD", ""),
		RedisDB:               getEnvInt("REDIS_DB", 0),
		KafkaEnabled:          getEnvBool("KAFKA_ENABLED", true),
		KafkaBrokers:          splitCSV(getEnv("KAFKA_BROKERS", "localhost:29092")),
		KafkaTopicEvents:      getEnv("KAFKA_TOPIC_EVENTS", "crm.events"),
		KafkaTopicRemind:      getEnv("KAFKA_TOPIC_REMINDERS", "crm.reminders"),
		KafkaConsumerGroup:    getEnv("KAFKA_CONSUMER_GROUP", "crm-backend-group"),
		JWTAccessSecret:       getEnv("JWT_ACCESS_SECRET", "change-me-access-secret-min-32-chars-dev"),
		JWTRefreshSecret:      getEnv("JWT_REFRESH_SECRET", "change-me-refresh-secret-min-32-chars-dev"),
		JWTAccessTTL:          accessTTL,
		JWTRefreshTTL:         refreshTTL,
		CORSAllowedOrigins:    splitCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost,http://localhost:5173")),
		YooKassaMode:          strings.ToLower(getEnv("YOOKASSA_MODE", "mock")),
		YooKassaAPIURL:        getEnv("YOOKASSA_API_URL", "https://api.yookassa.ru/v3"),
		YooKassaShopID:        getEnv("YOOKASSA_SHOP_ID", ""),
		YooKassaSecretKey:     getEnv("YOOKASSA_SECRET_KEY", ""),
		YooKassaReturnURL:     getEnv("YOOKASSA_RETURN_URL", "http://localhost/payments"),
		YooKassaWebhookSecret: getEnv("YOOKASSA_WEBHOOK_SECRET", ""),
		SMTPEnabled:           getEnvBool("SMTP_ENABLED", false),
		SMTPHost:              getEnv("SMTP_HOST", "localhost"),
		SMTPPort:              getEnvInt("SMTP_PORT", 1025),
		SMTPUsername:          getEnv("SMTP_USERNAME", ""),
		SMTPPassword:          getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:              getEnv("SMTP_FROM", "noreply@crm.local"),
		SMTPUseTLS:            getEnvBool("SMTP_USE_TLS", false),
		S3Enabled:             getEnvBool("S3_ENABLED", false),
		S3Endpoint:            getEnv("S3_ENDPOINT", "http://localhost:9000"),
		S3PublicURL:           getEnv("S3_PUBLIC_URL", "http://localhost:9000"),
		S3AccessKey:           getEnv("S3_ACCESS_KEY", getEnv("MINIO_ROOT_USER", "minioadmin")),
		S3SecretKey:           getEnv("S3_SECRET_KEY", getEnv("MINIO_ROOT_PASSWORD", "minioadmin123")),
		S3Bucket:              getEnv("S3_BUCKET", getEnv("MINIO_BUCKET", "crm-uploads")),
		S3Region:              getEnv("S3_REGION", getEnv("MINIO_REGION", "us-east-1")),
		S3UseSSL:              getEnvBool("S3_USE_SSL", false),
	}

	if cfg.AppEnv == "production" {
		if strings.Contains(cfg.JWTAccessSecret, "change-me") || len(cfg.JWTAccessSecret) < 24 {
			return nil, fmt.Errorf("JWT_ACCESS_SECRET must be set to a strong secret in production")
		}
		if strings.Contains(cfg.JWTRefreshSecret, "change-me") || len(cfg.JWTRefreshSecret) < 24 {
			return nil, fmt.Errorf("JWT_REFRESH_SECRET must be set to a strong secret in production")
		}
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return parsed
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
