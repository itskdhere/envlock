BINARY_NAME ?= envlock
ALIAS_NAME ?= el
# Updated by `make bump VERSION=X.Y.Z` (also regenerates winres).
RELEASE_VERSION := 0.12.0
VERSION ?= $(or $(shell git describe --tags --always),$(RELEASE_VERSION))
COMMIT ?= $(or $(shell git rev-parse --short HEAD),dev)
BUILD_DIR ?= bin
DIST_DIR ?= dist

# Pin cmd.exe so recipes behave the same whether make is launched from PowerShell or Git Bash.
ifeq ($(OS),Windows_NT)
SHELL := cmd.exe
EXE := .exe
endif

LDFLAGS := -s -w \
	-X github.com/itskdhere/envlock/cmd.Version=$(VERSION) \
	-X github.com/itskdhere/envlock/cmd.Commit=$(COMMIT)

WINRES := go run github.com/tc-hib/go-winres@v0.3.3 make --in winres/winres.json --arch amd64,arm64

.PHONY: all build test release clean winres bump

all: build

# Bump version across the repo, promote CHANGELOG.md [Unreleased], and regenerate winres.
# Optional: DATE=YYYY-MM-DD (defaults to today).
bump:
	go run scripts/bump.go $(if $(DATE),--date $(DATE)) $(VERSION)
	$(MAKE) winres

# Regenerate the committed Windows resources after changing winres/ or RELEASE_VERSION.
winres:
	$(WINRES) --file-version=$(RELEASE_VERSION) --product-version=$(RELEASE_VERSION)

build: export CGO_ENABLED := 0
build:
	go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY_NAME)$(EXE) .
	go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(ALIAS_NAME)$(EXE) .

test:
	go test -v ./...

release: clean
	@mkdir -p $(DIST_DIR) $(BUILD_DIR)/notices
	# Licence notices for the Go runtime and the dependencies compiled into each OS's binaries
	GOBIN=$(abspath $(BUILD_DIR))/tools go install github.com/google/go-licenses@v1.6.0
	for os in linux darwin windows; do \
		{ printf '================================================================================\nGo standard library and runtime (BSD-3-Clause)\nhttps://go.dev/LICENSE\n\n'; \
		cat "$$(go env GOROOT)/LICENSE"; \
		GOOS=$$os $(BUILD_DIR)/tools/go-licenses report . --ignore github.com/itskdhere/envlock --template scripts/third_party_licenses.tpl; \
		} > $(BUILD_DIR)/notices/$$os.txt || exit 1; \
	done

	# Linux AMD64
	@mkdir -p $(DIST_DIR)/tmp_linux_amd64
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/tmp_linux_amd64/$(BINARY_NAME) .
	cp $(DIST_DIR)/tmp_linux_amd64/$(BINARY_NAME) $(DIST_DIR)/tmp_linux_amd64/$(ALIAS_NAME)
	cp README.md LICENSE CHANGELOG.md $(DIST_DIR)/tmp_linux_amd64/
	cp $(BUILD_DIR)/notices/linux.txt $(DIST_DIR)/tmp_linux_amd64/THIRD_PARTY_LICENSES.txt
	cp $(DIST_DIR)/tmp_linux_amd64/$(BINARY_NAME) $(DIST_DIR)/$(BINARY_NAME)-linux-amd64
	tar -czf $(DIST_DIR)/$(BINARY_NAME)_$(VERSION)_linux_amd64.tar.gz -C $(DIST_DIR)/tmp_linux_amd64 .
	rm -rf $(DIST_DIR)/tmp_linux_amd64

	# Linux ARM64
	@mkdir -p $(DIST_DIR)/tmp_linux_arm64
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/tmp_linux_arm64/$(BINARY_NAME) .
	cp $(DIST_DIR)/tmp_linux_arm64/$(BINARY_NAME) $(DIST_DIR)/tmp_linux_arm64/$(ALIAS_NAME)
	cp README.md LICENSE CHANGELOG.md $(DIST_DIR)/tmp_linux_arm64/
	cp $(BUILD_DIR)/notices/linux.txt $(DIST_DIR)/tmp_linux_arm64/THIRD_PARTY_LICENSES.txt
	cp $(DIST_DIR)/tmp_linux_arm64/$(BINARY_NAME) $(DIST_DIR)/$(BINARY_NAME)-linux-arm64
	tar -czf $(DIST_DIR)/$(BINARY_NAME)_$(VERSION)_linux_arm64.tar.gz -C $(DIST_DIR)/tmp_linux_arm64 .
	rm -rf $(DIST_DIR)/tmp_linux_arm64

	# macOS Apple Silicon (ARM64)
	@mkdir -p $(DIST_DIR)/tmp_darwin_arm64
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/tmp_darwin_arm64/$(BINARY_NAME) .
	cp $(DIST_DIR)/tmp_darwin_arm64/$(BINARY_NAME) $(DIST_DIR)/tmp_darwin_arm64/$(ALIAS_NAME)
	cp README.md LICENSE CHANGELOG.md $(DIST_DIR)/tmp_darwin_arm64/
	cp $(BUILD_DIR)/notices/darwin.txt $(DIST_DIR)/tmp_darwin_arm64/THIRD_PARTY_LICENSES.txt
	cp $(DIST_DIR)/tmp_darwin_arm64/$(BINARY_NAME) $(DIST_DIR)/$(BINARY_NAME)-darwin-arm64
	tar -czf $(DIST_DIR)/$(BINARY_NAME)_$(VERSION)_darwin_arm64.tar.gz -C $(DIST_DIR)/tmp_darwin_arm64 .
	rm -rf $(DIST_DIR)/tmp_darwin_arm64

	# macOS Intel (AMD64)
	@mkdir -p $(DIST_DIR)/tmp_darwin_amd64
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/tmp_darwin_amd64/$(BINARY_NAME) .
	cp $(DIST_DIR)/tmp_darwin_amd64/$(BINARY_NAME) $(DIST_DIR)/tmp_darwin_amd64/$(ALIAS_NAME)
	cp README.md LICENSE CHANGELOG.md $(DIST_DIR)/tmp_darwin_amd64/
	cp $(BUILD_DIR)/notices/darwin.txt $(DIST_DIR)/tmp_darwin_amd64/THIRD_PARTY_LICENSES.txt
	cp $(DIST_DIR)/tmp_darwin_amd64/$(BINARY_NAME) $(DIST_DIR)/$(BINARY_NAME)-darwin-amd64
	tar -czf $(DIST_DIR)/$(BINARY_NAME)_$(VERSION)_darwin_amd64.tar.gz -C $(DIST_DIR)/tmp_darwin_amd64 .
	rm -rf $(DIST_DIR)/tmp_darwin_amd64

	# Stamp the release version into the Windows resources; the committed ones are restored after the Windows builds.
	$(WINRES) --file-version=$(VERSION) --product-version=$(VERSION)

	# Windows AMD64
	@mkdir -p $(DIST_DIR)/tmp_windows_amd64
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/tmp_windows_amd64/$(BINARY_NAME).exe .
	cp $(DIST_DIR)/tmp_windows_amd64/$(BINARY_NAME).exe $(DIST_DIR)/tmp_windows_amd64/$(ALIAS_NAME).exe
	cp README.md LICENSE CHANGELOG.md $(DIST_DIR)/tmp_windows_amd64/
	cp $(BUILD_DIR)/notices/windows.txt $(DIST_DIR)/tmp_windows_amd64/THIRD_PARTY_LICENSES.txt
	cp $(DIST_DIR)/tmp_windows_amd64/$(BINARY_NAME).exe $(DIST_DIR)/$(BINARY_NAME)-windows-amd64.exe
	(cd $(DIST_DIR)/tmp_windows_amd64 && zip -r ../$(BINARY_NAME)_$(VERSION)_windows_amd64.zip .)
	rm -rf $(DIST_DIR)/tmp_windows_amd64

	# Windows ARM64
	@mkdir -p $(DIST_DIR)/tmp_windows_arm64
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/tmp_windows_arm64/$(BINARY_NAME).exe .
	cp $(DIST_DIR)/tmp_windows_arm64/$(BINARY_NAME).exe $(DIST_DIR)/tmp_windows_arm64/$(ALIAS_NAME).exe
	cp README.md LICENSE CHANGELOG.md $(DIST_DIR)/tmp_windows_arm64/
	cp $(BUILD_DIR)/notices/windows.txt $(DIST_DIR)/tmp_windows_arm64/THIRD_PARTY_LICENSES.txt
	cp $(DIST_DIR)/tmp_windows_arm64/$(BINARY_NAME).exe $(DIST_DIR)/$(BINARY_NAME)-windows-arm64.exe
	(cd $(DIST_DIR)/tmp_windows_arm64 && zip -r ../$(BINARY_NAME)_$(VERSION)_windows_arm64.zip .)
	rm -rf $(DIST_DIR)/tmp_windows_arm64
	$(MAKE) winres

	# Install and uninstall scripts, served by the website (website/proxy.ts) from the latest release
	cp scripts/install.sh scripts/install.ps1 scripts/uninstall.sh scripts/uninstall.ps1 $(DIST_DIR)/

	# Generate SHA-256 Checksums
	(cd $(DIST_DIR) && rm -f checksums.txt && (sha256sum $(BINARY_NAME)* 2>/dev/null || shasum -a 256 $(BINARY_NAME)*) > checksums.txt)

clean:
ifeq ($(OS),Windows_NT)
	@rd /s /q $(BUILD_DIR) $(DIST_DIR) 2>nul || exit 0
else
	@rm -rf $(BUILD_DIR) $(DIST_DIR)
endif
