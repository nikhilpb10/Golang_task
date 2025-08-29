package kafka

import (
	"context"
	"encoding/json"

	"github.com/twmb/franz-go/pkg/kgo"
)

type Publisher interface {
	PublishOrderCreated(ctx context.Context, v any, key string) error
	Close() error
}

type Writer struct {
	cl    *kgo.Client
	topic string
}

func NewWriter(brokers []string, topic string) *Writer {
	cl, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
	)
	if err != nil {
		panic(err)
	}

	return &Writer{
		cl:    cl,
		topic: topic,
	}
}

func (w *Writer) PublishOrderCreated(ctx context.Context, v any, key string) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	record := &kgo.Record{
		Topic: w.topic,
		Key:   []byte(key),
		Value: b,
	}
	return w.cl.ProduceSync(ctx, record).FirstErr()
}

func (w *Writer) Close() error {
	w.cl.Close()
	return nil
}
