.PHONY: help build test test-v test-race vet fmt fmt-check tidy sample docker-sample clean ci

VERSION := 26.04.01

help:
	@echo "Firefly Framework for Go — v$(VERSION)"
	@echo ""
	@echo "Targets:"
	@echo "  build         go build ./... across the workspace"
	@echo "  test          go test ./... across the workspace"
	@echo "  test-v        go test -v ./..."
	@echo "  test-race     go test -race ./... across the workspace"
	@echo "  vet           go vet ./..."
	@echo "  fmt           gofmt -w ."
	@echo "  fmt-check     verify gofmt cleanliness"
	@echo "  tidy          go mod tidy in every module"
	@echo "  sample        run samples/orders/web"
	@echo "  docker-sample build the orders sample container image"
	@echo "  ci            fmt-check + vet + build + test"

build:
	@for m in $$(find . -mindepth 2 -maxdepth 4 -name go.mod -not -path './*/vendor/*'); do \
		dir=$$(dirname $$m); \
		echo "==> build $$dir"; \
		(cd $$dir && go build ./...) || exit 1; \
	done

test:
	@for m in $$(find . -mindepth 2 -maxdepth 4 -name go.mod -not -path './*/vendor/*'); do \
		dir=$$(dirname $$m); \
		echo "==> test $$dir"; \
		(cd $$dir && go test ./...) || exit 1; \
	done

test-v:
	@for m in $$(find . -mindepth 2 -maxdepth 4 -name go.mod -not -path './*/vendor/*'); do \
		dir=$$(dirname $$m); \
		echo "==> test $$dir"; \
		(cd $$dir && go test -v ./...) || exit 1; \
	done

vet:
	@for m in $$(find . -mindepth 2 -maxdepth 4 -name go.mod -not -path './*/vendor/*'); do \
		dir=$$(dirname $$m); \
		(cd $$dir && go vet ./...) || exit 1; \
	done

fmt:
	gofmt -w .

fmt-check:
	@out=$$(gofmt -l .); \
	if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

tidy:
	@for m in $$(find . -mindepth 2 -maxdepth 4 -name go.mod -not -path './*/vendor/*'); do \
		dir=$$(dirname $$m); \
		echo "==> tidy $$dir"; \
		(cd $$dir && go mod tidy) || exit 1; \
	done

test-race:
	@for m in $$(find . -mindepth 2 -maxdepth 4 -name go.mod -not -path './*/vendor/*'); do \
		dir=$$(dirname $$m); \
		echo "==> test -race $$dir"; \
		(cd $$dir && go test -race ./...) || exit 1; \
	done

sample:
	cd samples/orders/web && go run .

docker-sample:
	docker build -t firefly-orders-sample:$(VERSION) -f samples/orders/web/Dockerfile .

clean:
	@find . -name '*.test' -delete
	@find . -name 'coverage.*' -delete

ci: fmt-check vet build test
