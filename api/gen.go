//go:build generate

package api

//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen -o ../internal/adapters/http/gen/types.go -generate types -package gen openapi.yaml
//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen -o ../internal/adapters/http/gen/server.go -generate chi-server,strict-server -package gen openapi.yaml
//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen -o ../internal/adapters/http/gen/spec.go -generate spec -package gen openapi.yaml

// Генерация клиента
//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen -o ../pkg/client/http/types.go -generate types -package client openapi.yaml
//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen -o ../pkg/client/http/http_client.go -generate client -package client openapi.yaml
