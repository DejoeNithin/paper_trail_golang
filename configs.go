package auditer

import (
	"gorm.io/gorm"
)

// configs

var Service string

// DB
var DB *gorm.DB
var TxnDB *gorm.DB

func SetDB(db *gorm.DB) {
	DB = db
}

func GetDB() *gorm.DB {
	return DB
}

var Actions []string // To Do : Improvement

var SkipTables []string // To Do : Improvement

var DefaultUserId int

var enableDebugLogs bool

var useQueryConversionLogic bool

var IsTestEnv bool

func SetDefaultUserId(id int) {
	DefaultUserId = id
}

func GetDefaultUserId() int {
	return DefaultUserId
}

func SetService(service string) {
	Service = service
}

type Config struct {
	Service                 string
	DB                      *gorm.DB
	Actions                 []string
	SkipTables              []string
	DefaultUserId           int
	RegisterGlobalCallbacks bool
	UseQueryConversionLogic bool
	PushToAuditLogMS        bool
	AuditLogConfig          AuditLogConfig
	PushVersionInDB         bool
	VersionDBConfig         VersionDBConfig
	EnableDebugLogs         bool
	IsTestEnv               bool
}

func SetConfigs(c Config) error {
	enableDebugLogs = c.EnableDebugLogs
	InitLogger()

	IsTestEnv = c.IsTestEnv

	Service = c.Service

	if c.DB == nil && !IsTestEnv {
		return ErrDBNotSet
	}
	DB = c.DB

	if !IsTestEnv {
		newDB, err := NewGormDB(c.DB)
		if err != nil {
			return err
		}
		TxnDB = newDB
	}

	Actions = c.Actions

	SkipTables = c.SkipTables

	DefaultUserId = c.DefaultUserId

	useQueryConversionLogic = c.UseQueryConversionLogic

	if c.RegisterGlobalCallbacks {
		RegisterAllGlobalCallbacks(DB)
	}

	pushToAuditLogMS = c.PushToAuditLogMS

	if pushToAuditLogMS {
		alcKafkaBrokerURLs = c.AuditLogConfig.KafkaBrokerURLs

		alcTopic = c.AuditLogConfig.Topic
		if len(alcTopic) == 0 {
			return ErrTopicNotSet
		}

		err := InitAuditLogKafkaQueuer()
		if err != nil {
			return err
		}
	}

	pushVersionInDB = c.PushVersionInDB

	if pushVersionInDB {
		Log("PaperTrail not implemented")
	}

	return nil
}

// Audit Log configs
type AuditLogConfig struct {
	KafkaBrokerURLs []string
	Topic           string
}

var pushToAuditLogMS bool
var alcKafkaBrokerURLs []string
var alcTopic string

func SetPushToAuditLogMS(f bool) {
	pushToAuditLogMS = f
}

func GetPushToAuditLogMs() bool {
	return pushToAuditLogMS
}

func SetKafkaBrokerURLs(brokers []string) {
	alcKafkaBrokerURLs = brokers
}

func GetKafkaBrokerURLs() []string {
	return alcKafkaBrokerURLs
}

func SetKafkaAuditLogTopic(topic string) {
	alcTopic = topic
}

func GetKafkaAuditLogTopic() string {
	return alcTopic
}

// Not Implemented : To Do : Improvement
// VersionDB configs
type VersionDBConfig struct {
}

var pushVersionInDB bool
