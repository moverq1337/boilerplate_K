package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/crm-boilerplate/backend/internal/domain"
	kafkago "github.com/segmentio/kafka-go"
)

type EventHandler func(ctx context.Context, topic string, event domain.DomainEvent) error

type Consumer struct {
	brokers []string
	groupID string
	topics  []string
	logger  *slog.Logger
	handler EventHandler
}

func NewConsumer(brokers []string, groupID string, topics []string, logger *slog.Logger, handler EventHandler) *Consumer {
	return &Consumer{
		brokers: brokers,
		groupID: groupID,
		topics:  topics,
		logger:  logger,
		handler: handler,
	}
}

// Start runs one reader goroutine per topic until ctx is cancelled.
func (c *Consumer) Start(ctx context.Context) {
	for _, topic := range c.topics {
		go c.consumeTopic(ctx, topic)
	}
}

func (c *Consumer) consumeTopic(ctx context.Context, topic string) {
	reader := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:        c.brokers,
		GroupID:        c.groupID,
		Topic:          topic,
		MinBytes:       1,
		MaxBytes:       10e6,
		MaxWait:        500 * time.Millisecond,
		CommitInterval: time.Second,
	})
	defer func() {
		_ = reader.Close()
	}()

	c.logger.Info("kafka consumer started", "topic", topic, "group", c.groupID)

	for {
		msg, err := reader.ReadMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || ctx.Err() != nil {
				c.logger.Info("kafka consumer stopped", "topic", topic)
				return
			}
			c.logger.Warn("kafka read error, retrying", "topic", topic, "error", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(2 * time.Second):
				continue
			}
		}

		var event domain.DomainEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			c.logger.Warn("invalid kafka event payload", "topic", topic, "error", err)
			continue
		}

		if c.handler != nil {
			if err := c.handler(ctx, topic, event); err != nil {
				c.logger.Error("kafka event handler failed", "topic", topic, "event_type", event.Type, "error", err)
			}
		}
	}
}
