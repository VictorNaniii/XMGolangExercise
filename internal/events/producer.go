package events

import (
	"encoding/json"
	"fmt"

	"XMGolangExercise/pkg/logger"
	"github.com/IBM/sarama"
)

type EventType string

const (
	CompanyCreated EventType = "company.created"
	CompanyUpdated EventType = "company.updated"
	CompanyDeleted EventType = "company.deleted"
)

type Event struct {
	Type    EventType   `json:"type"`
	Payload interface{} `json:"payload"`
}

type Producer interface {
	Publish(eventType EventType, payload interface{}) error
	Close() error
}

type kafkaProducer struct {
	producer sarama.SyncProducer
	topic    string
	logger   logger.Logger
}

func NewKafkaProducer(brokers []string, topic string, log logger.Logger) (Producer, error) {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = 5

	producer, err := sarama.NewSyncProducer(brokers, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create kafka producer: %w", err)
	}

	return &kafkaProducer{
		producer: producer,
		topic:    topic,
		logger:   log,
	}, nil
}

func (p *kafkaProducer) Publish(eventType EventType, payload interface{}) error {
	event := Event{
		Type:    eventType,
		Payload: payload,
	}

	eventBytes, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	msg := &sarama.ProducerMessage{
		Topic: p.topic,
		Value: sarama.ByteEncoder(eventBytes),
	}

	partition, offset, err := p.producer.SendMessage(msg)
	if err != nil {
		p.logger.Error("failed to send event to kafka",
			logger.Error(err),
			logger.String("event_type", string(eventType)),
		)
		return fmt.Errorf("failed to send event: %w", err)
	}

	p.logger.Debug("event published",
		logger.String("event_type", string(eventType)),
		logger.Int("partition", int(partition)),
		logger.Int64("offset", offset),
	)

	return nil
}

func (p *kafkaProducer) Close() error {
	return p.producer.Close()
}
