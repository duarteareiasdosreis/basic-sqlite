binary_name = basic-sqlite
main_package_path = ./cmd

.PHONY: build
build:
	go build -o=/tmp/bin/${binary_name} ${main_package_path}

.PHONY: run
run: build
	/tmp/bin/${binary_name}

.PHONY: tidy
tidy:
	go mod tidy -v
	go fmt ./...

.PHONY: test
test:
	go test -v -race -buildvcs ./...
