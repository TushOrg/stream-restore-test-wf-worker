// Package temporal implements Temporal client adapters and interfaces.
package temporal

import (
	"context"
	"os"
	"sync"

	"go.temporal.io/sdk/client"
)

var (
	clientMap   sync.Map // map[string]client.Client
	clientMutex sync.Mutex
)

// GetTemporalClient returns a singleton client per namespace, thread-safe.
func GetTemporalClient(ctx context.Context, namespace string) (client.Client, error) {
	if val, ok := clientMap.Load(namespace); ok {
		return val.(client.Client), nil
	}

	clientMutex.Lock()
	defer clientMutex.Unlock()

	// Double-check after acquiring the lock
	if val, ok := clientMap.Load(namespace); ok {
		return val.(client.Client), nil
	}

	c, err := client.DialContext(ctx, client.Options{
		HostPort:  os.Getenv("TEMPORAL_HOST_PORT"),
		Namespace: namespace,
	})
	if err != nil {
		return nil, err
	}
	clientMap.Store(namespace, c)
	return c, nil
}

// CloseTemporalClients closes all clients.
func CloseTemporalClients() {
	clientMap.Range(func(_, value any) bool {
		if client, ok := value.(client.Client); ok && client != nil {
			client.Close()
		}
		return true
	})
}
