BINARY     := bering
MODULE     := github.com/geo-gaussian/bering
DESTDIR    ?= /usr/local/bin

.PHONY: build clean docs install uninstall vet format check-format check-yaml-ext
.PHONY: check-docs check-file-length check-inline-programs check-line-length
.PHONY: check-platforms check-spelling test coverage coverage-gate coverage-report
.PHONY: tidy check-pr-size

build:
	@scripts/build.sh "$(MODULE)" "bin/$(BINARY)"

tidy:
	go mod tidy

clean:
	rm -rf bin/

docs:
	@go run ./cmd/bering-docgen --markdown docs/cli-reference.md --man-dir bin/man/man1

install: build
	@scripts/install.sh "bin/$(BINARY)" "$(DESTDIR)" "$(BINARY)"

uninstall:
	@scripts/uninstall.sh "$(DESTDIR)" "$(BINARY)"

vet:
	go vet ./...

format:
	gofmt -w .

check-format:
	@scripts/quality-checks/formatting.sh

check-yaml-ext:
	@scripts/quality-checks/file-extensions.sh

check-docs:
	@scripts/quality-checks/documentation-links.sh

check-file-length:
	@scripts/quality-checks/file-lengths.sh

check-inline-programs:
	@scripts/quality-checks/inline-programs.sh

check-line-length:
	@scripts/quality-checks/line-lengths.sh

check-platforms:
	@scripts/quality-checks/platform-build.sh

check-spelling:
	pnpm run lint:spelling

BASE ?= $(if $(BASE_REF),$(BASE_REF),$(if $(GITHUB_BASE_REF),origin/$(GITHUB_BASE_REF),origin/main))
HEAD ?= $(if $(HEAD_REF),$(HEAD_REF),HEAD)

check-pr-size:
	@scripts/quality-checks/pull-request-size.sh --base "$(BASE)" --head "$(HEAD)"

test:
	go test -race -count=1 ./...

coverage:
	go test -race -count=1 -coverprofile=coverage.out -covermode=atomic ./...

coverage-gate: coverage
	@scripts/quality-checks/coverage-gate.sh coverage.out

coverage-report: coverage
	@scripts/quality-checks/coverage-report.sh coverage.out

.DEFAULT_GOAL := build
