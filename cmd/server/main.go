package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/micronetbd/file-sync-downloader/internal/config"
	"github.com/micronetbd/file-sync-downloader/internal/lock"
	"github.com/micronetbd/file-sync-downloader/internal/logic"
	"github.com/micronetbd/file-sync-downloader/internal/models/exchange"
	"github.com/micronetbd/file-sync-downloader/internal/path"
	loggerGolang "github.com/micronetbd/logger-golang"
	message "github.com/micronetbd/rabbitmq-golang/v3"
	"github.com/micronetbd/salesforce-golang"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

func main() {
	fmt.Println("Server is starting...")

	cfg := config.GetConfigFromEnv()

	// Context
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
		log.Printf("Received signal <%v>, attempting graceful shutdown", <-sigCh)

		// Cancel the context
		cancel()
	}()

	wg := &sync.WaitGroup{}

	// Set up OpenTelemetry.
	shutdown, err := loggerGolang.SetupOTelSDK(ctx, cfg.Logger)
	if err != nil {
		panic(err)
	}

	// Handle shutdown properly so nothing leaks.
	defer func() {
		err = errors.Join(err, shutdown(context.Background()))
	}()

	// Create logger (wraps *slog.Logger).
	logger := loggerGolang.NewLogger()

	// RabbitMQ
	broker, err := message.NewRabbitMQ(cfg.RabbitMQ, logger)
	defer func() {
		broker.Close()
	}()
	if err != nil {
		panic(fmt.Sprintf("failed to connect to RabbitMQ: %s", err))
	}

	// Salesforce client
	sf := salesforce.NewClient(cfg.Salesforce)

	// Lock
	locker := lock.New()

	logger.Debug("Server is starting...")

	// File Manager
	fm := path.NewManager()

	onError := func(err error) {
		err = fmt.Errorf("exiting the application with error: %v", err)
		logger.Error(err.Error())
		cancel()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()

		parser := message.NewRabbitMQParser[exchange.FolderMessage]()

		base := logic.NewBaseLogic(ctx, locker, logger, fm, broker, parser)
		folderLogic := logic.NewFolderLogic(base)

		err := folderLogic.Consume(ctx, exchange.FolderMessageExchangeName, exchange.FolderMessageQueueName)
		if err != nil {
			onError(err)
			return
		}

		<-ctx.Done()

		logger.Debug("Folder create message consumption exited")
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		parser := message.NewRabbitMQParser[exchange.StructureMessage]()

		base := logic.NewBaseLogic(ctx, locker, logger, fm, broker, parser)
		structureLogic := logic.NewStructureLogic(base)

		err := structureLogic.Consume(ctx, exchange.StructureMessageExchangeName, exchange.StructureMessageQueueName)
		if err != nil {
			onError(err)
			return
		}

		<-ctx.Done()

		logger.Debug("Structure create message consumption exited")
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		parser := message.NewRabbitMQParser[exchange.FileMessage]()

		base := logic.NewBaseLogic(ctx, locker, logger, fm, broker, parser)
		fileLogic := logic.NewFileLogic(base, sf, cfg.DownloadWorkersCount)

		err := fileLogic.Consume(ctx, exchange.FileMessageExchangeName, exchange.FileMessageQueueName)
		if err != nil {
			onError(err)
			return
		}

		<-ctx.Done()

		logger.Debug("File download message consumption exited")
	}()

	wg.Wait()

	logger.Debug("Server is shut down...")
}
