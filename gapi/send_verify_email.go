package gapi

import (
	"context"
	"errors"
	"time"

	"github.com/hibiken/asynq"
	db "github.com/vaibhav4280/simplebank/db/sqlc"
	"github.com/vaibhav4280/simplebank/worker"
)

// sendVerifyEmail queues a new link, at most about once a minute per user.
func (server *Server) sendVerifyEmail(ctx context.Context, user db.Users) error {
	recent, err := server.store.HasRecentVerifyEmail(ctx, db.HasRecentVerifyEmailParams{
		Username: user.Username,
		Email:    user.Email,
	})
	if err != nil || recent {
		return err
	}

	err = server.taskDistributor.DistributeTaskSendVerifyEmail(ctx,
		&worker.PayloadSendVerifyEmail{Username: user.Username, Email: user.Email},
		asynq.MaxRetry(10),
		asynq.Queue(worker.QueueCritical),
		asynq.Unique(time.Minute), // dedupes while still queued
	)
	if errors.Is(err, asynq.ErrDuplicateTask) {
		return nil
	}
	return err
}