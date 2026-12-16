# What the pipeline runs as this repository's check.
.PHONY: test
test:
	go vet ./...
	go test ./...

.PHONY: run
run: ## Serve on :8088 with the sample items
	go run ./cmd/larderd
