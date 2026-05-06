package logic

import (
	"context"
	"fmt"
	"github.com/micronetbd/file-sync-downloader/internal/lock"
	"github.com/micronetbd/file-sync-downloader/internal/path"
	message "github.com/micronetbd/rabbitmq-golang/v3"
	"log/slog"
	"time"
)

type Logic[M any] interface {
	Consume(ctx context.Context, exchangeName, queueName string) error
	Handle(ctx context.Context, data *M) error
}

type BaseLogic[T, M any] struct {
	ctx         context.Context
	locker      lock.Locker
	logger      *slog.Logger
	fileManager path.Manager
	broker      message.Broker[T]
	parser      message.Parser[T, M]
}

func NewBaseLogic[T, M any](
	ctx context.Context,
	locker lock.Locker,
	logger *slog.Logger,
	fm path.Manager,
	broker message.Broker[T],
	parser message.Parser[T, M],
) BaseLogic[T, M] {
	return BaseLogic[T, M]{
		ctx:         ctx,
		locker:      locker,
		logger:      logger,
		fileManager: fm,
		broker:      broker,
		parser:      parser,
	}
}

func (this *BaseLogic[T, M]) Consume(ctx context.Context, exchangeName, queueName string, handler func(ctx context.Context, data *M) error) error {
	deliveries, err := this.broker.Consume(ctx, exchangeName, queueName, nil)
	if err != nil {
		return err
	}

	for {
		select {
		case delivery, ok := <-deliveries:
			if !ok {
				this.logger.Warn(fmt.Sprintf("message consumption stopped in queue %s", queueName), slog.String("queueName", queueName))
				return nil
			}
			data, err := this.parser.Parse(delivery)
			if err != nil {
				this.logger.Error(fmt.Sprintf("message parsing error in queue %s: %s, <%v>", queueName, err.Error(), message.String(delivery)), slog.String("queueName", queueName))
				continue
			}

			err = handler(this.ctx, data)
			if err != nil {
				this.logger.Error(fmt.Sprintf("message handling error in queue %s: %s, <%v>", queueName, err.Error(), message.String(delivery)), slog.String("queueName", queueName))
				continue
			}
		case <-this.ctx.Done():
			return nil
		}
	}
}

func (this *BaseLogic[T, M]) lock(lockType string, path string) (error, func(), string) {
	lockPath, err := extractPrimaryDir(path)
	if err != nil {
		return fmt.Errorf("could not detect primary directory in path %s", path), nil, ""
	}

	lockName := lockType + ":" + lockPath
	err = this.locker.Acquire(lockName, 1*time.Minute)
	if err != nil {
		return fmt.Errorf("path is %s-locked: %w", lockType, err), nil, lockName
	}
	return nil, func() {
		_ = this.locker.Release(lockName)
	}, lockName
}

func (this *BaseLogic[T, M]) Lock(path string) (error, func(), string) {
	return this.lock("full", path)
}
