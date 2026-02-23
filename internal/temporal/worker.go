package temporal

import (
	"context"
	"encoding/json"
	"time"

	"github.com/alcionai/clues/clog"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

type TaskEnvelope struct {
	TaskID   string          `json:"taskId"`
	TaskType string          `json:"taskType"`
	TenantID string          `json:"tenantId"`
	PolicyID string          `json:"policyId"`
	Payload  json.RawMessage `json:"payload"`
}

// Worker is a struct that represents a Temporal worker.
type Worker struct {
	client client.Client
	worker worker.Worker
}

// NewWorker creates a new Temporal worker.
func NewWorker(ctx context.Context, workload string) (*Worker, error) {
	temporalCli, err := GetTemporalClient(ctx, workload)
	clog.Ctx(ctx).Infof("Inside NewWorker ...")
	if err != nil {
		clog.CtxErr(ctx, err).Error("failed to get temporal client")
		return nil, err
	}
	temporalWorker := worker.New(temporalCli, workload+"-backup", worker.Options{
		WorkerStopTimeout: 30 * time.Second,
	})

	temporalWorker.RegisterWorkflowWithOptions(func(ctx workflow.Context, jsonBytes []byte) (bool, error) {
		c := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
			StartToCloseTimeout: 30 * 24 * time.Hour,
			HeartbeatTimeout:    30 * time.Second,
		})
		var completedOrNot bool
		err := workflow.ExecuteActivity(c, workerActivity, jsonBytes).Get(c, &completedOrNot)
		return completedOrNot, err
	}, workflow.RegisterOptions{Name: "GenericTemporalTaskRunnerWorkflow"})

	temporalWorker.RegisterActivityWithOptions(workerActivity, activity.RegisterOptions{Name: "GenericTemporalTaskRunnerActivity"})

	err = temporalWorker.Start()
	if err != nil {
		clog.CtxErr(ctx, err).Error("failed to start temporal worker")
		return nil, err
	}

	return &Worker{client: temporalCli, worker: temporalWorker}, nil
}

func workerActivity(ctx context.Context, input []byte) (string, error) {
	var task TaskEnvelope
	if err := json.Unmarshal(input, &task); err != nil {
		return "", err
	}

	// Here you would typically dispatch the task to the appropriate handler
	// based on task.TaskType, task.TenantID, etc.
	// For this example, we'll just log the task ID.
	clog.Ctx(ctx).Infof("Processing task ID: %s of type: %s", task.TaskID, task.TaskType)

	// Simulate processing the task
	time.Sleep(2 * time.Second)

	return "Task " + task.TaskID + " processed successfully", nil
}
