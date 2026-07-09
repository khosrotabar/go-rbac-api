.PHONY: test tidy fmt migrate seed http grpc billing smoke

test:
	go test ./...

tidy:
	go mod tidy

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './.git/*')

migrate:
	RBAC_APPLICATION_AUTO_MIGRATE=true go run ./cmd/seed

seed:
	go run ./cmd/seed

http:
	go run ./cmd/httpserver

grpc:
	go run ./cmd/grpcserver

billing:
	go run ./examples/billing-service/cmd/server

smoke:
	bash scripts/smoke-test.sh
