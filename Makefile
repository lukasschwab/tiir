bin/glint: Makefile tools/lint/go.mod tools/lint/go.sum \
		$(shell find tools/lint -type d -o -name '*.go' ! -name '*_test.go')
	go -C tools/lint build -trimpath -buildvcs=false -o ../../$@ .

.PHONY: lint
lint: bin/glint
	$< -trimpath ./...
