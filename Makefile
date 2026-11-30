# TALOSCTL is a talosctl binary, v1.6 or later. The tests also need sops and
# age-keygen. GOTESTFLAGS are added to "go test", for example -race.
TALOSCTL ?=
GOTESTFLAGS ?=
GOTESTSUM := go run gotest.tools/gotestsum@v1.12.3
SUITES := root=. talplate=./internal/talplate checkjunit=./tools/checkjunit

.PHONY: build test dist

build:
	CGO_ENABLED=0 go build -trimpath -o build/talplate .

# The files of a release: make dist VERSION=vX.Y.Z
dist:
	@test -n "$(VERSION)" || { echo "set VERSION=vX.Y.Z"; exit 1; }
	mkdir -p build/dist
	for p in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do \
		CGO_ENABLED=0 GOOS=$${p%/*} GOARCH=$${p#*/} go build -trimpath \
			-ldflags "-s -w -X main.version=$(VERSION)" -o build/dist/talplate-$${p%/*}-$${p#*/} . || exit 1; \
	done
	cd build/dist && sha256sum talplate-* > SHA256SUMS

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
