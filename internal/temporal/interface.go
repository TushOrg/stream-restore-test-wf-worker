package temporal

import "context"

// TemporalCli defines the methods required to communicate with Temporal server.
// This interface is based on the official Temporal client.Client interface, but is used to ensure
// requests are always sent to the correct namespace and to allow for unit testing without requiring
// a running Temporal server.
type TemporalCli interface {
	GetTask(ctx context.Context, workload string) error
}
