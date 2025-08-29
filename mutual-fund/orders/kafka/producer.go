package kafka

import (
	"context"
	"encoding/json"
	"log"
	"orders/models"

	"github.com/twmb/franz-go/pkg/kgo"
)

type OrderProducer struct {
	client *kgo.Client
	topic  string
}

func NewOrderProducer(brokers []string, topic string) *OrderProducer {
	cl, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
	)
	if err != nil {
		log.Fatalf("Failed to create Kafka producer: %v", err)
	}

	return &OrderProducer{
		client: cl,
		topic:  topic,
	}
}

func (p *OrderProducer) SendOrder(order *models.Order) error {
	data, err := json.Marshal(order)
	if err != nil {
		return err
	}
	record := &kgo.Record{
		Topic: p.topic,
		Value: data,
	}
	p.client.Produce(context.Background(), record, nil)
	return nil
}
