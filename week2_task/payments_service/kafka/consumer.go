package kafka

import (
	"context"

	"github.com/rs/zerolog/log"
	"github.com/twmb/franz-go/pkg/kgo"
)

type Consumer struct {
	Topic   string
	Brokers []string
}

func NewConsumer(topic string, brokers []string) *Consumer {
	return &Consumer{Topic: topic, Brokers: brokers}
}

func (c *Consumer) ConsumeRecords(handler func([]byte)) {
	if c.Topic == "" {
		panic("invalid topic")
	}
	if len(c.Brokers) < 1 {
		panic("invalid brokers")
	}

	client, err := kgo.NewClient(
		kgo.SeedBrokers(c.Brokers...),
		kgo.ConsumeTopics(c.Topic),
	)
	if err != nil {
		panic(err)
	}
	defer client.Close()

	ctx := context.Background()
	for {
		fetches := client.PollFetches(ctx)
		if errs := fetches.Errors(); len(errs) > 0 {
			for _, e := range errs {
				log.Error().Err(e.Err).Str("topic", e.Topic).Msg("error while consuming")
			}
			continue
		}

		iter := fetches.RecordIter()
		for !iter.Done() {
			record := iter.Next()
			log.Info().
				Str("topic", record.Topic).
				Bytes("value", record.Value).
				Msg("Record Consumed Successfully")

			handler(record.Value)
		}
	}
}
