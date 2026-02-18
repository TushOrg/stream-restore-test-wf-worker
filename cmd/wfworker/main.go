package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	serverapi "wfworker/api/generated/wfworker"
	workerserver "wfworker/api/server"

	"github.com/alcionai/clues/clog"
)

func main() {
	ctx := context.Background()

	clogSettings := clog.Settings{
		Level:  clog.LevelDebug,
		Format: clog.FormatToJSON,
	}

	clog.Init(ctx, clogSettings)

	defer func() {
		if r := recover(); r != nil {
			clog.Ctx(ctx).With("stack", string(debug.Stack())).Error("panic: " + r.(error).Error())
			os.Exit(1)
		}
	}()

	ctx, ctxCancelFn := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer ctxCancelFn()

	runServer(ctx)
}

func runServer(ctx context.Context) {

	workerServerInstance := workerserver.NewWorkerServer()
	workerServerInstance.RegisterWorker(ctx)

	srvHandler := serverapi.NewStrictHandlerWithOptions(workerServerInstance, nil, serverapi.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(writer http.ResponseWriter, request *http.Request, err error) {
			clog.Ctx(ctx).Error("request error", err)
			http.Error(writer, err.Error(), http.StatusBadRequest)
		},
	})

	httpHandler := serverapi.HandlerWithOptions(srvHandler, serverapi.GorillaServerOptions{})

	server := &http.Server{
		Addr:         ":8080",
		Handler:      httpHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	errCh := make(chan error, 1)

	// Start the server in a goroutine
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	// Fail fast if the server fails to start
	case err := <-errCh:
		clog.CtxErr(ctx, err).Error("HTTP server failed")
	// Otherwise wait for termination signal
	case <-ctx.Done():
		clog.Ctx(ctx).Info("Terminating...")
	}

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Println("Graceful shutdown failed", err)
	}
}
