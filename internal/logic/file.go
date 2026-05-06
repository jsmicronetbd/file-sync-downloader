package logic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/micronetbd/file-sync-downloader/internal/file"
	"github.com/micronetbd/file-sync-downloader/internal/models/exchange"
	"github.com/micronetbd/file-sync-downloader/internal/path"
	"github.com/micronetbd/salesforce-golang"
	amqp "github.com/rabbitmq/amqp091-go"
	"log/slog"
	"path/filepath"
	"strings"
)

type FileLogic struct {
	BaseLogic[amqp.Delivery, exchange.FileMessage]
	Processor    path.Processor
	Downloader   file.Downloader
	sf           salesforce.Client
	workersCount int
}

func NewFileLogic(base BaseLogic[amqp.Delivery, exchange.FileMessage], sf salesforce.Client, workersCount int) Logic[exchange.FileMessage] {
	return &FileLogic{
		BaseLogic:    base,
		Processor:    path.NewProcessor(base.fileManager),
		Downloader:   file.NewDownloader(),
		sf:           sf,
		workersCount: workersCount,
	}
}

type docrio struct {
	Url string `json:"url"`
}

type response[T any] struct {
	Data T `json:"data"`
	Meta struct {
		Error *struct {
			Message string `json:"message"`
			Code    string `json:"code"`
		}
	} `json:"meta"`
}

func (this *FileLogic) getURL(ctx context.Context, ID, versionID string) (string, error) {
	apiPath := fmt.Sprintf("/api/docrio/file?id=%s&versionId=%s", ID, versionID)

	bytes, err := this.sf.Get(ctx, apiPath)
	if err != nil {
		return "", err
	}

	var res response[docrio]
	err = json.Unmarshal(bytes, &res)
	if err != nil {
		return "", err
	}
	if res.Meta.Error != nil && res.Meta.Error.Message != "" {
		return "", errors.New(res.Meta.Error.Message)
	}

	if res.Data.Url == "" {
		return "", fmt.Errorf("empty url for %s / %s", ID, versionID)
	}

	return res.Data.Url, nil
}

func (this *FileLogic) createWorker(ctx context.Context, workerId int, messages <-chan *exchange.FileMessage) {
	workerIdString := fmt.Sprintf("[File Download Worker #%d] ", workerId)
	this.logger.Debug(fmt.Sprintf("%sstarted", workerIdString))
	for msg := range messages {
		this.logger.Debug(fmt.Sprintf("%sprocessing message %v", workerIdString, msg))

		err := this.Handle(ctx, msg)
		if err != nil {
			this.logger.Warn(fmt.Sprintf("%serror processing message <%v>: <%v>", workerIdString, msg, err))
		}
	}

	this.logger.Debug(fmt.Sprintf("%sstopped", workerIdString))
}

func (this *FileLogic) Handle(ctx context.Context, data *exchange.FileMessage) error {
	if data == nil {
		return fmt.Errorf("unexpected nil exchange.FileMessage message")
	}

	// Logger context
	attrs := []any{
		slog.String("fileID", data.ID),
		slog.String("versionID", data.VersionID),
		slog.String("parentDir", data.ParentDir),
		slog.String("name", data.Name),
		slog.String("path", data.Path),
	}

	failure := func(err error, severity exchange.Severity) error {
		this.logger.Error(err.Error(), attrs...)
		return this.broker.Publish(ctx, exchange.FileFailureExchangeName, "", exchange.FileFailureMessage{
			ID:        data.ID,
			VersionID: data.VersionID,
			Severity:  severity,
		})
	}

	fatal := func(err error) error {
		return failure(err, exchange.FATAL)
	}

	retry := func(err error) error {
		return failure(err, exchange.REGULAR)
	}

	success := func(name, path, parentDir string) error {
		// @note the path here should be local
		if !isStoragePath(path) {
			return fatal(fmt.Errorf("unexpected path: %s should be in storage folder", path))
		}

		if len(path) < len(parentDir) {
			return fatal(fmt.Errorf("unexpected path: %s is shorter than parent path %s", path, parentDir))
		}

		var relPath string
		if len(path) == len(parentDir) {
			if path != parentDir {
				return fatal(fmt.Errorf("unexpected path: %s is not in parent path %s", path, parentDir))
			}
		} else if len(path) > len(parentDir) {
			if parentDir+"/" != path[:len(parentDir)+1] {
				return fatal(fmt.Errorf("unexpected path: %s is not in parent path %s", path, parentDir))
			}
			relPath = path[len(parentDir)+1:]
		}

		return this.broker.Publish(ctx, exchange.FileSuccessExchangeName, "", exchange.FileSuccessMessage{
			ID:        data.ID,
			VersionID: data.VersionID,
			Name:      name,
			Path:      relPath,
		})
	}

	parentDir := filepath.Clean(storageFolder + "/" + data.ParentDir)
	if !isStoragePath(parentDir) {
		err := fmt.Errorf("parent path is outside of storage root: %s", parentDir)
		return fatal(err)
	}

	// Locking directory
	err, unlock, _ := this.Lock(parentDir)
	if err != nil {
		return retry(err)
	}
	defer unlock()

	if ok, _ := this.fileManager.Exists(parentDir); !ok {
		err := fmt.Errorf("parent path does not exist: %s", parentDir)
		return retry(err)
	}

	if ok, _ := this.fileManager.IsDir(parentDir); !ok {
		err := fmt.Errorf("parent path is not a folder: %s", parentDir)
		return retry(err)
	}

	fileDir := filepath.Clean(parentDir + "/" + data.Path)
	if !isStoragePath(parentDir) {
		err := fmt.Errorf("file folder is outside of storage root: %s", fileDir)
		return fatal(err)
	}

	preparedDir, err := this.Processor.PrepareDir(fileDir)
	if err != nil {
		err = fmt.Errorf("could not prepare folder %s: %w", fileDir, err)
		return retry(err)
	}

	filePath := preparedDir + "/" + data.Name

	// When no force download check the file exists first
	if !data.ForceDownload {
		ok, _ := this.fileManager.IsFile(filePath)
		if ok {
			return success(filepath.Base(filePath), filepath.Dir(filePath), parentDir)
		}
	}

	preparedFilePath, err := this.Processor.PrepareFilePath(filePath)
	if err != nil {
		err = fmt.Errorf("could not prepare file path for %s: %w", filePath, err)
		return retry(err)
	}

	url, err := this.getURL(ctx, data.ID, data.VersionID)
	if err != nil {
		err = fmt.Errorf("could not get URL for %s / %s: %w", data.ID, data.VersionID, err)
		return fatal(err)
	}

	err = this.Downloader.Download(url, preparedFilePath)
	if err != nil {
		// do not retry "file not found"
		if strings.Contains(err.Error(), "file not found") {
			return fatal(err)
		}

		err = fmt.Errorf("could not save file %s to %s: %w", url, preparedFilePath, err)
		return retry(err)
	}

	return success(filepath.Base(preparedFilePath), filepath.Dir(preparedFilePath), parentDir)
}

func (this *FileLogic) Consume(ctx context.Context, exchangeName, queueName string) error {
	messages := make(chan *exchange.FileMessage)
	defer close(messages)

	for workerId := 1; workerId <= this.workersCount; workerId++ {
		go this.createWorker(ctx, workerId, messages)
	}

	return this.BaseLogic.Consume(ctx, exchangeName, queueName, func(_ context.Context, data *exchange.FileMessage) error {
		messages <- data
		return nil
	})
}
