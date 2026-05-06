package config

import (
	"github.com/joho/godotenv"
	loggerGolang "github.com/micronetbd/logger-golang"
	message "github.com/micronetbd/rabbitmq-golang/v3"
	"github.com/micronetbd/salesforce-golang"
	"log"
	"os"
	"strconv"
)

func GetConfigFromEnv() *Config {
	cfg := getConfig()
	if !cfg.loaded {
		err := godotenv.Load(envFilePath)
		if err != nil {
			log.Printf(".env file was not loaded")
		}

		// DownloadWorkersCount
		v := os.Getenv("DOWNLOAD_WORKERS_COUNT")
		if v != "" {
			if count, err := strconv.Atoi(v); err == nil && count > 0 {
				cfg.DownloadWorkersCount = count
			}
		}

		cfg.Logger = loggerGolang.NewLoggerExporterConfig()

		cfg.RabbitMQ = message.GetConfigFromEnv()

		cfg.Salesforce = &salesforce.Config{
			Url:      os.Getenv("SF_PROXY_URL"),
			Username: os.Getenv("SF_PROXY_BASIC_AUTH_USER"),
			Password: os.Getenv("SF_PROXY_BASIC_AUTH_PASS"),
		}

		cfg.loaded = true
	}
	return cfg
}
