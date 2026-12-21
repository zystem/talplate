# TALOSCTL is a talosctl binary, v1.6 or later. The tests also need sops and
# age-keygen. GOTESTFLAGS are added to "go test", for example -race.
TALOSCTL ?=
GOTESTFLAGS ?=
GOTESTSUM := go run gotest.tools/gotestsum@v1.12.3
SUITES := root=. talplate=./internal/talplate checkjunit=./tools/checkjunit tools=./tools

# Pinned tools, built with the toolchain of go.mod so that they can read it.
TOOL := GOTOOLCHAIN=$$(go env GOVERSION) go run
STATICCHECK := honnef.co/go/tools/cmd/staticcheck@v0.8.2
GOVULNCHECK := golang.org/x/vuln/cmd/govulncheck@v1.10.0
GOLANGCI := github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
# The least statement coverage, in percent.
COVERAGE := 80

.PHONY: build test lint golangci vuln cover fuzz

build:
	CGO_ENABLED=0 go build -trimpath -o build/talplate .

# One fuzz target: make fuzz TARGET=FuzzRender FUZZTIME=60s. The seeds and the saved
# crashes run as tests first; the result is a JUnit file that checkjunit reads. A
# crash is written to internal/talplate/testdata/fuzz/ and is kept as a regression test.
FUZZTIME ?= 60s
fuzz:
	@test -n "$(TARGET)" || { echo "set TARGET=FuzzXxx"; exit 1; }
	mkdir -p build
	$(GOTESTSUM) --junitfile build/fuzz-$(TARGET).xml -- -count=1 -timeout 3h -run '^$(TARGET)$$' -fuzz '^$(TARGET)$$' -fuzztime $(FUZZTIME) ./internal/talplate
	go run ./tools/checkjunit build/fuzz-$(TARGET).xml

lint:
	$(TOOL) $(STATICCHECK) -checks all ./...

# The linters are listed in .golangci.yml; a finding is mended, never switched off.
golangci:
	$(TOOL) $(GOLANGCI) run ./...

vuln:
	$(TOOL) $(GOVULNCHECK) ./...

# The statements of all packages that any test runs.
cover:
	@test -n "$(TALOSCTL)" || { echo "set TALOSCTL=/path/to/talosctl"; exit 1; }
	mkdir -p build
	TALOSCTL="$(abspath $(TALOSCTL))" go test -count=1 -coverpkg=./... -coverprofile=build/cover.out ./...
	go tool cover -func=build/cover.out | sh tools/min-coverage.sh $(COVERAGE)

# Each test program writes a JUnit file. go test's exit code is the verdict, and
# checkjunit also fails on a missing, cut, empty or partly skipped result.
test:
	@test -n "$(TALOSCTL)" || { echo "set TALOSCTL=/path/to/talosctl (v1.14.7)"; exit 1; }
	mkdir -p build
	rm -f build/*.xml
	gofmt -l . | (! grep .)
	go vet ./...
	status=0; for s in $(SUITES); do \
		TALOSCTL="$(abspath $(TALOSCTL))" $(GOTESTSUM) --junitfile build/$${s%%=*}.xml -- -count=1 $(GOTESTFLAGS) $${s#*=} || status=1; \
	done; \
	go run ./tools/checkjunit $(foreach s,$(SUITES),build/$(firstword $(subst =, ,$(s))).xml) || status=1; \
	exit $$status
