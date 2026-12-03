.PHONY: test lint run-backend run-frontend

test:
	cd backend && go test -p 1 ./...

lint:
	cd backend && go vet ./... && golangci-lint run
	cd frontend && npm run lint && npx tsc --noEmit

run-backend:
	cd backend && go run ./cmd/api

run-frontend:
	cd frontend && npm run dev
