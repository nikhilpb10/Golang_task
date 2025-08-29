package kafka

import (
	"context"
	"encoding/json"
	"log"
	"order/models"
	"order/repositories"

	"github.com/twmb/franz-go/pkg/kgo"
)

type OrderCreatedEvent struct {
	OrderID      string `json:"order_id"`
	CustomerName string `json:"customer_name"`
	Address      string `json:"address"`
	Item         string `json:"item"`
	Size         string `json:"size"`
	CreatedAt    string `json:"created_at"`
}

func StartConsumer(ctx context.Context, brokers []string, groupID, topic string, repo repositories.IOrderRepository) func() error {
	cl, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.ConsumerGroup(groupID),
		kgo.ConsumeTopics(topic),
	)
	if err != nil {
		log.Fatalf("failed to create kafka client: %v", err)
	}

	go func() {
		defer cl.Close()

		for {
			if ctx.Err() != nil {
				return
			}

			fetches := cl.PollFetches(ctx)
			if errs := fetches.Errors(); len(errs) > 0 {
				for _, e := range errs {
					log.Printf("kafka fetch error: topic=%s partition=%d: %v", e.Topic, e.Partition, e.Err)
				}
				continue
			}

			fetches.EachPartition(func(p kgo.FetchTopicPartition) {
				for _, rec := range p.Records {
					var evt OrderCreatedEvent
					if err := json.Unmarshal(rec.Value, &evt); err != nil {
						log.Printf("kafka consumer: bad payload: %v", err)
						continue
					}

					_ = repo.UpsertOrder(&models.Orders{
						OrderID:      evt.OrderID,
						CustomerName: evt.CustomerName,
						Address:      evt.Address,
						Item:         evt.Item,
						Size:         evt.Size,
						Status:       "PLACED",
					})

					_ = repo.AppendOrderEvent(evt.OrderID, "CREATED", nil)
				}

				cl.CommitRecords(ctx, p.Records...)
			})
		}
	}()

	return func() error {
		cl.Close()
		return nil
	}
}
