package logic

import (
	"context"
	"fmt"
	"github.com/micronetbd/file-sync-downloader/internal/models/exchange"
	"github.com/micronetbd/file-sync-downloader/internal/path"
	amqp "github.com/rabbitmq/amqp091-go"
	"log/slog"
	"path/filepath"
)

type StructureLogic struct {
	BaseLogic[amqp.Delivery, exchange.StructureMessage]
	Processor path.Processor
}

func NewStructureLogic(base BaseLogic[amqp.Delivery, exchange.StructureMessage]) Logic[exchange.StructureMessage] {
	return &StructureLogic{
		BaseLogic: base,
		Processor: path.NewProcessor(base.fileManager),
	}
}

func (this *StructureLogic) Consume(ctx context.Context, exchangeName, queueName string) error {
	return this.BaseLogic.Consume(ctx, exchangeName, queueName, this.Handle)
}

func prepareSubDirs(path string, structure []exchange.FolderStructureItem) []string {
	res := []string{}
	for _, item := range structure {
		if item.Name == "" {
			continue
		}

		p := path + "/" + item.Name
		if len(item.Subfolders) == 0 {
			res = append(res, p)
		} else {
			res = append(res, prepareSubDirs(p, item.Subfolders)...)
		}
	}
	return res
}

func (this *StructureLogic) Handle(ctx context.Context, data *exchange.StructureMessage) error {
	if data == nil {
		return fmt.Errorf("unexpected nil exchange.StructureMessage message")
	}

	this.logger.Debug(fmt.Sprintf("[%s] processing message %v", "StructureLogic", data))

	// Logger context
	attrs := []any{
		slog.String("type", data.Type),
		slog.String("name", data.Name),
		slog.String("path", data.Path),
	}

	success := func() error {
		return this.broker.Publish(this.ctx, exchange.StructureSuccessExchangeName, "", exchange.StructureSuccessMessage{
			Type: data.Type,
			Name: data.Name,
		})
	}

	failure := func(err error) error {
		this.logger.Error(err.Error(), attrs...)
		return this.broker.Publish(this.ctx, exchange.StructureFailureExchangeName, "", exchange.StructureFailureMessage{
			Type: data.Type,
			Name: data.Name,
		})
	}

	folderPath := filepath.Clean(storageFolder + "/" + data.Path)

	if !isStoragePath(folderPath) {
		err := fmt.Errorf("path is outside of storage root: %s", folderPath)
		return failure(err)
	}

	// Locking directory
	err, unlock, _ := this.Lock(folderPath)
	if err != nil {
		return failure(err)
	}
	defer unlock()

	// Check destination exists
	if ok, _ := this.fileManager.Exists(folderPath); !ok {
		err := fmt.Errorf("folder is missing: %s", folderPath)
		return failure(err)
	}

	// Check it is a directory
	if ok, _ := this.fileManager.IsDir(folderPath); !ok {
		err := fmt.Errorf("path %s exists and is not a folder", folderPath)
		return failure(err)
	}

	for _, sub := range prepareSubDirs(folderPath, data.Structure) {
		_, err := this.Processor.PrepareDir(sub)
		if err != nil {
			this.logger.Warn(fmt.Sprintf("failed to create directory %s: %s", sub, err.Error()), attrs...)
		}
	}

	return success()
}
