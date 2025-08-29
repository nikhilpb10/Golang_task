package workerbo

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"orders/droolsclient"
	"orders/models"
	"orders/redis"

	"github.com/twmb/franz-go/pkg/kgo"
)

func StartBOConsumer(brokers []string, topic string) {
	cl, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.ConsumeTopics(topic),
		kgo.ConsumerGroup("bo-worker-group"),
	)
	if err != nil {
		log.Fatalf("Failed to create Kafka consumer: %v", err)
	}
	defer cl.Close()
	fmt.Println("BO Worker started and listening...")
	ctx := context.Background()

	var order models.Order
	for {
		fetches := cl.PollFetches(ctx)
		fetches.EachPartition(func(p kgo.FetchTopicPartition) {
			for _, record := range p.Records {
				// var order models.Order
				if err := json.Unmarshal(record.Value, &order); err != nil {
					fmt.Println("Invalid Kafka message:", err)
					continue
				}
				fmt.Printf("Received order: %+v\n", order)
				currentNAV, err := redis.GetNAV(order.SchemeCode)
				if err != nil {
					fmt.Printf("Failed to get NAV from Redis: %v\n", err)
					continue
				}
				updatedNAV := calculateNewNAV(currentNAV, order.Side, order.Amount)
				err = redis.SetNAV(order.SchemeCode, updatedNAV)
				if err != nil {
					fmt.Printf("Redis NAV update failed: %v\n", err)
					continue
				}
				fmt.Printf("NAV for %s updated: %.4f → %.4f\n", order.SchemeCode, currentNAV, updatedNAV)
			}
		})
	}
	approved, reason := droolsclient.ValidateOrder(order)
	if !approved {
		log.Printf("Order %d rejected by Drools: %s", order.ID, reason)
		continue
	}
}

func calculateNewNAV(currentNAV float64, side string, amount float64) float64 {
	change := amount / 100000.0

	if side == "BUY" {
		return math.Round((currentNAV+change)*10000) / 10000
	}
	return math.Round((currentNAV-change)*10000) / 10000
}
