package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sms-store/models"

	"github.com/segmentio/kafka-go"
)

// ⚡ Create a specific error just for bad JSON data
var ErrInvalidJSON = errors.New("invalid json format")

type SMSWriter interface {
	SaveSMS(record models.SMSRecord) error
}

type Consumer struct {
	DB SMSWriter
}

func (c *Consumer) ProcessMessage(msgValue []byte) error {
	var smsRecord models.SMSRecord
	err := json.Unmarshal(msgValue, &smsRecord)
	if err != nil {
		return ErrInvalidJSON // Return our specific Poison Pill error
	}

	return c.DB.SaveSMS(smsRecord) // Return the DB error (if any)
}

func (c *Consumer) Start() {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{"kafka:9092"},
		Topic:    "sms_events",
		GroupID:  "sms_consumer_group",
		MinBytes: 10e3,
		MaxBytes: 10e6,
	})

	defer reader.Close()

	fmt.Println("🎧 Kafka Consumer started, listening for messages...")

	for {
		// FetchMessage does NOT auto-commit the offset — we control when to commit
		msg, err := reader.FetchMessage(context.Background())
		if err != nil {
			log.Printf("❌ Error fetching message: %v\n", err)
			continue
		}

		err = c.ProcessMessage(msg.Value)
		if err != nil {
			// 1. POISON PILL: bad JSON will never succeed, skip and commit
			if err == ErrInvalidJSON {
				log.Printf("⚠️ POISON PILL: Bad data received, skipping. Data: %s\n", string(msg.Value))
				if commitErr := reader.CommitMessages(context.Background(), msg); commitErr != nil {
					log.Printf("⚠️ Failed to commit poison pill offset: %v\n", commitErr)
				}
				continue
			}

			// 2. DB FAILURE: crash WITHOUT committing — Kafka will redeliver on restart
			log.Fatalf("🚨 CRITICAL: Database failure! Crashing to preserve Kafka offset for redelivery. Error: %v\n", err)
		}

		// Only commit AFTER the message is successfully saved to MongoDB
		if commitErr := reader.CommitMessages(context.Background(), msg); commitErr != nil {
			log.Printf("⚠️ Failed to commit offset: %v\n", commitErr)
		}

		fmt.Printf("✅ Successfully processed and saved SMS\n")
	}
}