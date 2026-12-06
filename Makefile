.PHONY: run test build docker fmt vet terraform-fmt

run:
	go run ./cmd/server

test:
	go test -race ./...

build:
	CGO_ENABLED=0 go build -trimpath -o bin/server ./cmd/server

docker:
	docker build -t deploy-guard:dev .

fmt:
	gofmt -w .

vet:
	go vet ./...

terraform-fmt:
	terraform -chdir=terraform/ecs fmt -recursive
	terraform -chdir=terraform/eks fmt -recursive
