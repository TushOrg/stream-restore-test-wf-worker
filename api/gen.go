package api

//go:generate echo "Generating code for wf-worker..."
//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen --config=config/wf-worker.types.cfg.yaml spec/wf-worker.openapi.yaml
//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen --config=config/wf-worker.server.cfg.yaml spec/wf-worker.openapi.yaml

//go:generate echo "Generating code for workload-container..."
//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen --config=config/workload-container.types.cfg.yaml spec/workload-container.openapi.yaml
//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen --config=config/workload-container-client.cfg.yaml spec/workload-container.openapi.yaml
