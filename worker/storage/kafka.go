package storage

import (
	"fmt"
	"github.com/segmentio/kafka-go"
	"log"
)

func ConnectKafka(brokers []string, topic string, groupId string) (*kafka.Reader, error) {
	ok, err := topicExists(brokers[0], topic)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("topic %q does not exist", topic)
	}

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  groupId,
		MaxBytes: 1000e6,
	})

	log.Println("Connected to kafka topic:", topic)
	return r, nil
}

func topicExists(broker string, topic string) (bool, error) {
	conn, err := kafka.Dial("tcp", broker)
	if err != nil {
		return false, err
	}
	defer conn.Close()

	partitions, err := conn.ReadPartitions()
	if err != nil {
		return false, err
	}

	for _, p := range partitions {
		if p.Topic == topic {
			return true, nil
		}
	}

	return false, nil
}
