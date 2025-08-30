generate-grpc:
	protoc --go_out=. --go-grpc_out=. internal/gateway/proto/rocket.proto

docker-up:
	docker compose up -d

docker-down:
	docker compose down

fmt:
	go fmt ./...

vet:
	go vet ./...

http: fmt vet
	go run . http

test:
	go test -v ./...