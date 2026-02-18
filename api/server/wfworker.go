package service

import (
	"context"
	serverapi "wfworker/api/generated/wfworker"
	"wfworker/internal/temporal"

	"github.com/alcionai/clues/clog"
)

var _ serverapi.StrictServerInterface = (*WorkerServer)(nil)

type WorkerServer struct {
	// Add fields as necessary
}

func NewWorkerServer() *WorkerServer {
	return &WorkerServer{}
}

func (wh *WorkerServer) RegisterWorker(ctx context.Context) error {
	_, err := temporal.NewWorker(ctx, "github")
	if err != nil {
		clog.CtxErr(ctx, err).Error("failed to register worker")
		return err
	}
	return nil
}

// Define methods for WorkerHandler to handle various API endpoints
func (wh *WorkerServer) ReceiveTaskCompletion(ctx context.Context, params serverapi.ReceiveTaskCompletionRequestObject) (serverapi.ReceiveTaskCompletionResponseObject, error) {
	return serverapi.ReceiveTaskCompletion200Response{}, nil
}

func (wh *WorkerServer) HealthCheck(ctx context.Context, request serverapi.HealthCheckRequestObject) (serverapi.HealthCheckResponseObject, error) {
	return serverapi.HealthCheck200JSONResponse{Status: "ok"}, nil
}
