package logic

import (
	"context"
	"errors"
	"fmt"
	"github.com/micronetbd/file-sync-downloader/internal/lock"
	"github.com/micronetbd/file-sync-downloader/internal/models/exchange"
	amqp "github.com/rabbitmq/amqp091-go"
	"log/slog"
	"path/filepath"
)

type FolderLogic struct {
	BaseLogic[amqp.Delivery, exchange.FolderMessage]
}

func NewFolderLogic(base BaseLogic[amqp.Delivery, exchange.FolderMessage]) Logic[exchange.FolderMessage] {
	return &FolderLogic{
		BaseLogic: base,
	}
}

func (this *FolderLogic) Handle(ctx context.Context, data *exchange.FolderMessage) error {
	if data == nil {
		return fmt.Errorf("unexpected nil exchange.FolderMessage message")
	}

	this.logger.Debug(fmt.Sprintf("[%s] processing message %v", "FolderLogic", data))

	var oldPath string
	if data.RealPath != nil {
		oldPath = *data.RealPath
	}

	// Logger context
	attrs := []any{
		slog.String("type", data.Type),
		slog.String("name", data.Name),
		slog.String("newPath", data.Path),
		slog.String("oldPath", oldPath),
	}

	// @todo consider detecting fatal errors
	failure := func(err error) error {
		this.logger.Error(err.Error(), attrs...)
		return this.broker.Publish(this.ctx, exchange.FolderFailureExchangeName, "", exchange.FolderFailureMessage{
			Type: data.Type,
			Name: data.Name,
		})
	}

	success := func(path string) error {
		// @note the path here should be local
		if !isStoragePath(path) {
			return failure(fmt.Errorf("unexpected path: %s", path))
		}

		return this.broker.Publish(this.ctx, exchange.FolderSuccessExchangeName, "", exchange.FolderSuccessMessage{
			Type: data.Type,
			Name: data.Name,
			Path: path[len(storageFolder)+1:],
		})
	}

	var oldPathLockName string

	// Check if we need to move the old path
	var move bool
	if oldPath != "" {
		oldPath = filepath.Clean(storageFolder + "/" + oldPath)

		if !isStoragePath(oldPath) {
			err := fmt.Errorf("old path is outside of storage root: %s", oldPath)
			return failure(err)
		}

		// Locking directory
		err, unlock, lockName := this.Lock(oldPath)
		if err != nil {
			return failure(err)
		}
		defer unlock()

		oldPathLockName = lockName

		move, _ = this.fileManager.Exists(oldPath)
		if !move {
			this.logger.Warn(fmt.Sprintf("old path %s does not exist", oldPath), attrs...)
		}
	}

	if data.Path == "" {
		err := fmt.Errorf("empty destination path")
		return failure(err)
	}

	newPath := filepath.Clean(storageFolder + "/" + data.Path)

	if !isStoragePath(newPath) {
		err := fmt.Errorf("new path is outside of storage root: %s", newPath)
		return failure(err)
	}

	// Locking directory
	err, unlock, newPathLockName := this.Lock(newPath)
	if err != nil {
		// Locked?
		if errors.Is(err, lock.LockedError) {
			// Same lock path?
			if newPathLockName == oldPathLockName {
				if newPath == oldPath {
					// @todo check the directory actually exists
					return success(newPath)
				} else {
					return failure(fmt.Errorf("path collision: %w", err))
				}
			} else {
				return failure(err)
			}
		} else {
			return failure(err)
		}
	}
	defer unlock()

	if ok, _ := this.fileManager.Exists(newPath); ok {
		// Check it is a folder
		if ok, _ := this.fileManager.IsDir(newPath); !ok {
			err := fmt.Errorf("new path exists but is not a folder: %s", newPath)
			return failure(err)
		}

		// If we need to move
		if move {
			err := fmt.Errorf("new and old paths %s and %s both exist", newPath, oldPath)
			return failure(err)
		}

		return success(newPath)
	}

	// Create parent folder.
	parentDir := filepath.Dir(newPath)
	if ok, _ := this.fileManager.Exists(parentDir); ok {
		// Check it is a folder
		if ok, _ := this.fileManager.IsDir(parentDir); !ok {
			err := fmt.Errorf("parent path %s for %s exists and is not a folder", parentDir, newPath)
			return failure(err)
		}
	} else {
		err := this.fileManager.MakeDir(parentDir)
		if err != nil {
			err = fmt.Errorf("parent folder %s was not created for %s: %w", parentDir, newPath, err)
			return failure(err)
		}
	}

	// If we need to move
	if move {
		err := this.fileManager.Move(oldPath, newPath)
		if err != nil {
			err = fmt.Errorf("%s was not moved to %s: %w", oldPath, newPath, err)
			return failure(err)
		}

		return success(newPath)
	} else {
		err := this.fileManager.MakeDir(newPath)
		if err != nil {
			err = fmt.Errorf("could not create path %s: %w", newPath, err)
			return failure(err)
		}

		return success(newPath)
	}
}

func (this *FolderLogic) Consume(ctx context.Context, exchangeName, queueName string) error {
	return this.BaseLogic.Consume(ctx, exchangeName, queueName, this.Handle)
}
