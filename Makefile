ONELINT ?= onelint

.PHONY: test verify validate test-adapters

test:
	go test -race -shuffle=on ./...
	cd tests && go test -race -shuffle=on ./...

verify:
	go build ./...
	go vet ./...
	cd tests && go build ./... && go vet ./...
	$(MAKE) test

validate:
	@command -v "$(ONELINT)" >/dev/null || { echo "Cannot find $(ONELINT). Put a development build of onelint on PATH or set ONELINT to its path." >&2; exit 1; }
	"$(ONELINT)" --config .onelint.validation.yml config

test-adapters:
	@command -v "$(ONELINT)" >/dev/null || { echo "Cannot find $(ONELINT). Put a development build of onelint on PATH or set ONELINT to its path." >&2; exit 1; }
	@for dir in linters/*/ formatters/*/; do \
		[ -f "$${dir}adapter.star" ] || continue; \
		"$(ONELINT)" adapter test "$$dir" || exit 1; \
	done
