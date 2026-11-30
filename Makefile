# TALOSCTL is a talosctl binary, v1.14 or later. The tests also need sops and
# age-keygen. GOTESTFLAGS are added to "go test", for example -race.
TALOSCTL ?=
GOTESTFLAGS ?=
GOTESTSUM := go run gotest.tools/gotestsum@v1.12.3
SUITES := root=. talplate=./internal/talplate checkjunit=./tools/checkjunit

.PHONY: build test

build:
	CGO_ENABLED=0 go build -trimpath -o build/talplate .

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
