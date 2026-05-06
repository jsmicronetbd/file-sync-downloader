package config

import (
	loggerGolang "github.com/micronetbd/logger-golang"
	message "github.com/micronetbd/rabbitmq-golang/v3"
	"github.com/micronetbd/salesforce-golang"
)

var cfg *Config

const defaultDownloadWorkersCount = 5

type Config struct {
	loaded bool

	DownloadWorkersCount int

	Logger     *loggerGolang.LoggerExporterConfig
	RabbitMQ   *message.RabbitMQConfig
	Salesforce *salesforce.Config
}

func getConfig() *Config {
	if cfg == nil {
		cfg = &Config{
			loaded: false,

			DownloadWorkersCount: defaultDownloadWorkersCount,
		}
	}

	return cfg
}
