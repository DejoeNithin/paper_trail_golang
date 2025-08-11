package auditer

import (
	"encoding/json"
	"fmt"

	"github.com/Shopify/sarama"
)

// [Using Sarama Kafka]

type PushEvent struct {
	Msg   []byte
	Topic string
}

func NewKafkaPushEvent(msg []byte, topic string) PushEvent {
	return PushEvent{
		Msg:   msg,
		Topic: topic,
	}
}

type MessageQueuer interface {
	Enqueue(PushEvent) error
}

type KafkaQueuer struct {
	sarama.SyncProducer
}

func PushEventToSaramaProducerMsg(event PushEvent) *sarama.ProducerMessage {
	return &sarama.ProducerMessage{
		Topic: event.Topic,
		Value: sarama.ByteEncoder(event.Msg),
	}
}

// Enqueue
func (kq *KafkaQueuer) Enqueue(event PushEvent) error {
	msg := PushEventToSaramaProducerMsg(event)

	_, _, err := kq.SendMessage(msg)
	if err != nil {
		return fmt.Errorf("error in enqueueing msg : %v", err.Error())
	}
	zlog.Debugln("Msg Queued To Kafka")

	return nil
}

func (kq *KafkaQueuer) PushAuditLog(auditLog AuditLog, topic string) error {
	event, err := AuditLogToPushEvent(auditLog, topic)
	if err != nil {
		zlog.Errorln("err in AuditLogToPushEvent : " + err.Error())
		return err
	}

	err = kq.Enqueue(*event)
	if err != nil {
		zlog.Errorln("err in Enqueue AuditLog : " + err.Error())
		return err
	}

	return nil
}

// Default sarama config
func GetDefaultSaramaProducerConfig() *sarama.Config {
	config := sarama.NewConfig()
	config.Producer.Partitioner = sarama.NewRandomPartitioner
	config.Producer.RequiredAcks = 1
	config.Producer.Retry.Max = 5
	config.Producer.Return.Successes = true

	return config
}

// NewKafkaQueuer
func NewKafkaQueuer(brokers []string) (*KafkaQueuer, error) {
	config := GetDefaultSaramaProducerConfig()

	producer, err := sarama.NewSyncProducer(brokers, config)
	if err != nil {
		return nil, fmt.Errorf("error initialising the producer : %v", err.Error())
	}

	return &KafkaQueuer{producer}, nil
}

func AuditLogToPushEvent(auditLog AuditLog, topic string) (*PushEvent, error) {
	auditLogBytes, err := json.Marshal(auditLog)
	if err != nil {
		zlog.Errorln("Failed to marshal audit log : " + err.Error())
		return nil, err
	}
	zlog.Debugln("Msg : " + string(auditLogBytes))

	PushEvent := NewKafkaPushEvent(auditLogBytes, topic)
	return &PushEvent, nil
}

// Initialise KafkaQueuer
var alcKafkaQueuer *KafkaQueuer

func InitAuditLogKafkaQueuer() error {
	kq, err := NewKafkaQueuer(alcKafkaBrokerURLs)
	if err != nil {
		zlog.Errorln("err in InitAuditLogKafkaQueuer : " + err.Error())
		return err
	}

	alcKafkaQueuer = kq

	return nil
}
