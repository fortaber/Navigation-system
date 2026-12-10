package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/segmentio/kafka-go"
)

const (
	kafkaBroker = "localhost:9092"
	topicName   = "points_upsert"
	pointID     = uint64(1)
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	value, err := json.Marshal(pointID)
	if err != nil {
		log.Fatalf("marshal point ID: %v", err)
	}

	writer := &kafka.Writer{
		Addr:         kafka.TCP(kafkaBroker),
		Topic:        topicName,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
	}
	defer func() {
		if err := writer.Close(); err != nil {
			log.Printf("close Kafka writer: %v", err)
		}
	}()

	if err := writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(strconv.FormatUint(pointID, 10)),
		Value: value,
	}); err != nil {
		log.Fatalf("send message to Kafka: %v", err)
	}

	fmt.Printf("sent point ID %d to topic %q\n", pointID, topicName)
}
