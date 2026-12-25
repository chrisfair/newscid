# NewScid Makefile
# Automated dependency management, testing, and building

.DEFAULT_GOAL := help
.PHONY: help deps setup dev build build-tui build-frontend generate test functional-test test-coverage lint scan grype clean clean-dist run serve \
        install install-user uninstall \
        appimage package-appimage snap package-snap deb package-deb pacman package-pacman aur rpm package-rpm \
        chocolatey choco package-chocolatey package-choco brew homebrew package-brew \
        flatpak package-flatpak android android-apk packages package package-all package-checksums release-local \
        version bump-patch bump-minor bump-major tag-release

# Application Metadata & Versioning (Single source of truth: VERSION)
VERSION_FILE := VERSION
APP_NAME     ?= newscid
APP_TITLE    ?= NewScid
APP_VERSION  ?= $(shell cat $(VERSION_FILE) 2>/dev/null || echo 1.0.0)
APP_RELEASE  ?= 1
APP_ARCH     ?= amd64
APP_DESC     ?= Modern Chess Information Database (Scid vs. PC Rewrite)
APP_AUTHOR   ?= Christopher Patrick Fair
APP_EMAIL    ?= christopherpatrickfair@gmail.com
APP_URL      ?= https://gitlab.com/bughouse1/newscid

# Standard installation paths
PREFIX       ?= /usr/local
DESTDIR      ?=

# Build & Git Metadata
GIT_COMMIT   ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "development")
BUILD_DATE   ?= $(shell date -u +'%Y-%m-%dT%H:%M:%SZ')
LDFLAGS      := -X newscid/pkg/version.Version=$(APP_VERSION) \
                -X newscid/pkg/version.GitCommit=$(GIT_COMMIT) \
                -X newscid/pkg/version.BuildDate=$(BUILD_DATE)

# Build Directories & Artifacts
BIN_DIR     := build/bin
DIST_DIR    := build/dist
STAGING_DIR := build/staging
BINARY      := $(BIN_DIR)/$(APP_NAME)

GRYPE_BIN   := $(shell command -v grype 2> /dev/null || echo "$$HOME/.local/bin/grype")

# Color definitions
CYAN   := \033[36m
GREEN  := \033[32m
YELLOW := \033[33m
BLUE   := \033[34m
RED    := \033[31m
BOLD   := \033[1m
RESET  := \033[0m

help: ## Display this help menu with all available targets
	@printf "$(BOLD)$(CYAN)========================================================================$(RESET)\n"
	@printf "$(BOLD)$(CYAN)  NewScid - Modern Chess Information Database (Scid vs. PC Rewrite)$(RESET)\n"
	@printf "$(BOLD)$(CYAN)========================================================================$(RESET)\n"
	@printf "$(BOLD)Usage:$(RESET) make $(GREEN)<target>$(RESET)\n\n"
	@printf "$(BOLD)Available Targets:$(RESET)\n"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(GREEN)%-20s$(RESET) %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@printf "\n$(BOLD)Quick Start:$(RESET)\n"
	@printf "  1. $(YELLOW)make deps$(RESET)        # Install mise toolchain and dependencies\n"
	@printf "  2. $(YELLOW)make test$(RESET)        # Run all unit and integration tests\n"
	@printf "  3. $(YELLOW)make build$(RESET)       # Build standalone production binary\n"
	@printf "  4. $(YELLOW)make packages$(RESET)    # Build all distribution packages\n"
	@printf "  5. $(YELLOW)make dev$(RESET)         # Launch interactive development mode\n\n"

deps: setup ## Alias for setup (installs all toolchain and library dependencies)

setup: ## Setup toolchain via mise, download Go modules, and install npm packages
	@printf "$(BOLD)$(BLUE)==> Installing toolchain via mise...$(RESET)\n"
	@mise install
	@printf "$(BOLD)$(BLUE)==> Downloading Go modules...$(RESET)\n"
	@go mod tidy
	@go mod download
	@printf "$(BOLD)$(BLUE)==> Installing frontend dependencies via npm...$(RESET)\n"
	@cd frontend && npm install
	@printf "$(BOLD)$(GREEN)✔ Dependencies installed successfully.$(RESET)\n"

dev: ## Run live development server with hot-reload (Wails Dev)
	@printf "$(BOLD)$(BLUE)==> Starting Wails development server...$(RESET)\n"
	@wails dev

build: ## Build the standalone production binary and companion CLI workstation tools (build/bin/newscid*)
	@printf "$(BOLD)$(BLUE)==> Building NewScid production desktop application (v$(APP_VERSION), commit $(GIT_COMMIT))...$(RESET)\n"
	@mkdir -p $(BIN_DIR)
	@$(MAKE) build-frontend
	@unset GOROOT; go build -tags "desktop,production,webkit2_41" -ldflags "$(LDFLAGS)" -o $(BINARY) .
	@printf "$(BOLD)$(BLUE)==> Building companion workstation CLI binaries (newscid-tui, newscid-import, newscid-fairplay, newscid-scout)...$(RESET)\n"
	@unset GOROOT; go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/newscid-tui ./cmd/newscid-tui
	@unset GOROOT; go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/newscid-import ./cmd/newscid-import
	@unset GOROOT; go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/newscid-fairplay ./cmd/newscid-fairplay
	@unset GOROOT; go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/newscid-scout ./cmd/newscid-scout
	@printf "$(BOLD)$(GREEN)✔ Binaries built at $(BIN_DIR)/newscid{,-tui,-import,-fairplay,-scout}$(RESET)\n"

build-tui: ## Build standalone Kitty Protocol / TrueColor terminal workstation binary (no GTK/WebKit required)
	@mkdir -p $(BIN_DIR)
	@unset GOROOT; go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/newscid-tui ./cmd/newscid-tui
	@printf "$(BOLD)$(GREEN)✔ Built $(BIN_DIR)/newscid-tui$(RESET)\n"


build-frontend: ## Compile the Vue 3 + Vite frontend assets
	@printf "$(BOLD)$(BLUE)==> Compiling Vue 3 frontend...$(RESET)\n"
	@cd frontend && npm run build
	@printf "$(BOLD)$(GREEN)✔ Frontend compiled.$(RESET)\n"

generate: ## Regenerate TypeScript bindings from Go App service
	@printf "$(BOLD)$(BLUE)==> Generating Wails TypeScript bindings...$(RESET)\n"
	@wails generate module
	@printf "$(BOLD)$(GREEN)✔ Bindings generated in frontend/wailsjs/$(RESET)\n"

test: ## Run all Go unit and integration tests with testify
	@printf "$(BOLD)$(BLUE)==> Running test suite across all packages...$(RESET)\n"
	@go test -v -count=1 ./...
	@printf "$(BOLD)$(GREEN)✔ All tests passed successfully.$(RESET)\n"

functional-test: ## Run end-to-end functional playthrough across all 108 App RPC subsystems
	@printf "$(BOLD)$(BLUE)==> Running comprehensive functional playthrough harness...$(RESET)\n"
	@python3 functional_tester.py
	@printf "$(BOLD)$(GREEN)✔ Functional playthrough passed with 100%% success.$(RESET)\n"

test-coverage: ## Run tests with code coverage analysis
	@printf "$(BOLD)$(BLUE)==> Running tests with coverage...$(RESET)\n"
	@go test -count=1 -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out
	@printf "$(BOLD)$(GREEN)✔ Coverage profile saved to coverage.out$(RESET)\n"

lint: ## Run static analysis and linting on Go and TypeScript code
	@printf "$(BOLD)$(BLUE)==> Checking Go code (go vet)...$(RESET)\n"
	@go vet ./...
	@printf "$(BOLD)$(BLUE)==> Typechecking Vue 3 code (vue-tsc)...$(RESET)\n"
	@cd frontend && npx vue-tsc --noEmit
	@printf "$(BOLD)$(GREEN)✔ Linting and typechecks passed.$(RESET)\n"

grype: scan

scan: ## Scan project dependencies and binaries for CVEs with Grype
	@if [ ! -x "$(GRYPE_BIN)" ]; then \
		printf "$(BOLD)$(BLUE)==> Installing grype to $$HOME/.local/bin...$(RESET)\n"; \
		mkdir -p "$$HOME/.local/bin"; \
		curl -sSfL https://get.anchore.io/grype | sh -s -- -b "$$HOME/.local/bin"; \
	fi
	@if command -v govulncheck >/dev/null 2>&1; then \
		printf "$(BOLD)$(BLUE)==> Running govulncheck...$(RESET)\n"; \
		govulncheck -tags webkit2_41 ./...; \
	fi
	@printf "$(BOLD)$(BLUE)==> Scanning project for CVEs with Grype...$(RESET)\n"
	@$(GRYPE_BIN) dir:. --sort-by severity
	@printf "$(BOLD)$(BLUE)==> Auditing frontend production dependencies...$(RESET)\n"
	@cd frontend && npm audit --omit=dev

run: ## Run the built production application binary
	@if [ -f build/bin/newscid ]; then \
		printf "$(BOLD)$(BLUE)==> Launching build/bin/newscid...$(RESET)\n"; \
		./build/bin/newscid; \
	else \
		printf "$(BOLD)$(YELLOW)Binary not found. Building first...$(RESET)\n"; \
		$(MAKE) build && ./build/bin/newscid; \
	fi

serve: build ## Run NewScid in standalone web / mobile server mode (for Android / browser / PWA)
	@if [ -f build/bin/newscid ]; then \
		printf "$(BOLD)$(BLUE)==> Launching NewScid Server on http://0.0.0.0:8080...$(RESET)\n"; \
		./build/bin/newscid serve --host 0.0.0.0 --port 8080; \
	else \
		$(MAKE) build && ./build/bin/newscid serve --host 0.0.0.0 --port 8080; \
	fi

# ==============================================================================
# Versioning & Release Management
# ==============================================================================

version: ## Display current version, git commit, and build metadata
	@printf "$(BOLD)Application:$(RESET) $(CYAN)$(APP_TITLE)$(RESET)\n"
	@printf "$(BOLD)Version:    $(RESET) $(GREEN)v$(APP_VERSION)$(RESET) (from $(VERSION_FILE))\n"
	@printf "$(BOLD)Git Commit: $(RESET) $(YELLOW)$(GIT_COMMIT)$(RESET)\n"
	@printf "$(BOLD)Build Date: $(RESET) $(BLUE)$(BUILD_DATE)$(RESET)\n"

bump-patch: ## Bump semantic patch version (e.g. 1.0.0 -> 1.0.1)
	@./packaging/scripts/bump-version.sh patch

bump-minor: ## Bump semantic minor version (e.g. 1.0.0 -> 1.1.0)
	@./packaging/scripts/bump-version.sh minor

bump-major: ## Bump semantic major version (e.g. 1.0.0 -> 2.0.0)
	@./packaging/scripts/bump-version.sh major

tag-release: ## Create and annotate git release tag for current version
	@printf "$(BOLD)$(BLUE)==> Creating git release tag v$(APP_VERSION)...$(RESET)\n"
	@if [ -n "$$(git status --porcelain)" ]; then \
		printf "$(BOLD)$(YELLOW)Warning: Working directory has uncommitted changes. Please commit first.$(RESET)\n"; \
		exit 1; \
	fi
	@git tag -a "v$(APP_VERSION)" -m "Release v$(APP_VERSION)"
	@printf "$(BOLD)$(GREEN)✔ Tag v$(APP_VERSION) created successfully.$(RESET)\n"
	@printf "  Run $(YELLOW)git push origin v$(APP_VERSION)$(RESET) to publish tag.\n"

# ==============================================================================
# Packaging Targets
# ==============================================================================

appimage: build ## Build standalone Linux AppImage package (.AppImage)
	@APP_VERSION=$(APP_VERSION) ./packaging/scripts/build-appimage.sh $(BINARY) $(DIST_DIR)

package-appimage: appimage ## Alias for appimage

snap: build ## Build Canonical Snap package (.snap)
	@APP_VERSION=$(APP_VERSION) ./packaging/scripts/build-snap.sh $(BINARY) $(DIST_DIR)

package-snap: snap ## Alias for snap

deb: build ## Build Debian/Ubuntu package (.deb)
	@APP_VERSION=$(APP_VERSION) APP_RELEASE=$(APP_RELEASE) ./packaging/scripts/build-deb.sh $(BINARY) $(DIST_DIR)

package-deb: deb ## Alias for deb

pacman: build ## Build Arch Linux pacman package (.pkg.tar.*)
	@APP_VERSION=$(APP_VERSION) APP_RELEASE=$(APP_RELEASE) ./packaging/scripts/build-pacman.sh $(BINARY) $(DIST_DIR)

package-pacman: pacman ## Alias for pacman

aur: ## Push latest PKGBUILD and .SRCINFO directly to Arch User Repository (AUR)
	@./packaging/scripts/push-aur.sh

rpm: build ## Build Red Hat / Fedora / openSUSE RPM package (.rpm)
	@APP_VERSION=$(APP_VERSION) APP_RELEASE=$(APP_RELEASE) ./packaging/scripts/build-rpm.sh $(BINARY) $(DIST_DIR)

package-rpm: rpm ## Alias for rpm

chocolatey: ## Build Windows Chocolatey package (.nupkg)
	@APP_VERSION=$(APP_VERSION) ./packaging/scripts/build-chocolatey.py $(DIST_DIR)

choco: chocolatey ## Alias for chocolatey
package-chocolatey: chocolatey ## Alias for chocolatey
package-choco: chocolatey ## Alias for chocolatey

brew: build ## Build macOS Homebrew Cask and Formula (.rb + .zip)
	@APP_VERSION=$(APP_VERSION) ./packaging/scripts/build-brew.sh $(BINARY) $(DIST_DIR)

homebrew: brew ## Alias for brew
package-brew: brew ## Alias for brew

flatpak: build ## Build Flatpak bundle or staged export package
	@APP_VERSION=$(APP_VERSION) ./packaging/scripts/build-flatpak.sh $(BINARY) $(DIST_DIR)

package-flatpak: flatpak ## Alias for flatpak

android: android-apk ## Build standalone installable Android APK and Termux ARM64 binary

android-apk: ## Build standalone installable Android APK package (.apk)
	@./packaging/scripts/build-android.sh

packages: appimage snap deb pacman rpm chocolatey brew flatpak android package-checksums ## Build all distribution packages (Linux, Windows, macOS, Android)
	@printf "\n$(BOLD)$(GREEN)========================================================================$(RESET)\n"
	@printf "$(BOLD)$(GREEN)✔ All packages successfully generated in $(DIST_DIR)/$(RESET)\n"
	@printf "$(BOLD)$(GREEN)========================================================================$(RESET)\n"
	@ls -lh $(DIST_DIR)

package: packages ## Alias for packages
package-all: packages ## Alias for packages

package-checksums: ## Generate SHA-256 checksums for all packages in build/dist/
	@printf "$(BOLD)$(BLUE)==> Generating SHA-256 checksums in $(DIST_DIR)/SHA256SUMS...$(RESET)\n"
	@mkdir -p $(DIST_DIR)
	@cd $(DIST_DIR) && rm -f SHA256SUMS && sha256sum * > SHA256SUMS 2>/dev/null || true
	@printf "$(BOLD)$(GREEN)✔ SHA256SUMS generated.$(RESET)\n"

release-local: packages ## Build all packages locally and publish/upload release to GitHub via gh CLI
	@printf "$(BOLD)$(BLUE)==> Publishing release v$(APP_VERSION) locally via gh CLI...$(RESET)\n"
	@if command -v gh >/dev/null 2>&1; then \
		if gh release view "v$(APP_VERSION)" >/dev/null 2>&1; then \
			printf "$(BOLD)$(YELLOW)Release v$(APP_VERSION) already exists. Uploading/clobbering assets...$(RESET)\n"; \
			gh release upload "v$(APP_VERSION)" $(DIST_DIR)/* --clobber; \
		else \
			printf "$(BOLD)$(GREEN)Creating new GitHub release v$(APP_VERSION)...$(RESET)\n"; \
			gh release create "v$(APP_VERSION)" $(DIST_DIR)/* --title "NewScid v$(APP_VERSION)" --notes "Release v$(APP_VERSION) generated locally."; \
		fi; \
		printf "$(BOLD)$(GREEN)✔ Local release v$(APP_VERSION) published successfully.$(RESET)\n"; \
	else \
		printf "$(BOLD)$(RED)gh CLI not found. Please install gh or upload files in $(DIST_DIR) manually.$(RESET)\n"; \
		exit 1; \
	fi


# ==============================================================================
# Installation Targets
# ==============================================================================

install: build ## Install NewScid and companion CLI tools to system (supports DESTDIR and PREFIX)
	@printf "$(BOLD)$(BLUE)==> Installing NewScid to $(DESTDIR)$(PREFIX)...$(RESET)\n"
	@mkdir -p $(DESTDIR)$(PREFIX)/bin $(DESTDIR)$(PREFIX)/share/applications $(DESTDIR)$(PREFIX)/share/metainfo $(DESTDIR)$(PREFIX)/share/mime/packages $(DESTDIR)$(PREFIX)/share/man/man1 $(DESTDIR)$(PREFIX)/share/icons/hicolor/scalable/apps
	@install -Dm755 $(BINARY) $(DESTDIR)$(PREFIX)/bin/$(APP_NAME)
	@install -Dm755 $(BIN_DIR)/newscid-tui $(DESTDIR)$(PREFIX)/bin/newscid-tui
	@install -Dm755 $(BIN_DIR)/newscid-import $(DESTDIR)$(PREFIX)/bin/newscid-import
	@install -Dm755 $(BIN_DIR)/newscid-fairplay $(DESTDIR)$(PREFIX)/bin/newscid-fairplay
	@install -Dm755 $(BIN_DIR)/newscid-scout $(DESTDIR)$(PREFIX)/bin/newscid-scout
	@install -Dm644 packaging/desktop/newscid.desktop $(DESTDIR)$(PREFIX)/share/applications/newscid.desktop
	@install -Dm644 packaging/desktop/org.newscid.NewScid.metainfo.xml $(DESTDIR)$(PREFIX)/share/metainfo/org.newscid.NewScid.metainfo.xml
	@install -Dm644 packaging/desktop/newscid.mime.xml $(DESTDIR)$(PREFIX)/share/mime/packages/newscid.xml
	@install -Dm644 packaging/man/newscid.1 $(DESTDIR)$(PREFIX)/share/man/man1/newscid.1
	@if [ -f LICENSE ]; then \
		install -Dm644 LICENSE $(DESTDIR)$(PREFIX)/share/licenses/$(APP_NAME)/LICENSE; \
	fi
	@if [ -f build/appicon.svg ]; then \
		install -Dm644 build/appicon.svg $(DESTDIR)$(PREFIX)/share/icons/hicolor/scalable/apps/newscid.svg; \
	fi
	@python3 packaging/scripts/generate-icons.py build/appicon.png build/staging/icons 2>/dev/null || true
	@for size in 16 32 48 64 128 256 512 1024; do \
		if [ -f "build/staging/icons/$${size}x$${size}.png" ]; then \
			install -Dm644 "build/staging/icons/$${size}x$${size}.png" "$(DESTDIR)$(PREFIX)/share/icons/hicolor/$${size}x$${size}/apps/newscid.png"; \
		fi \
	done
	@if [ -z "$(DESTDIR)" ]; then \
		update-desktop-database $(PREFIX)/share/applications 2>/dev/null || true; \
		update-mime-database $(PREFIX)/share/mime 2>/dev/null || true; \
		gtk-update-icon-cache -q -t -f $(PREFIX)/share/icons/hicolor 2>/dev/null || true; \
	fi
	@printf "$(BOLD)$(GREEN)✔ NewScid v$(APP_VERSION) and companion CLI tools installed to $(DESTDIR)$(PREFIX)/bin/$(RESET)\n"

install-user: ## Install NewScid to user local environment (~/.local)
	@$(MAKE) install PREFIX=$(HOME)/.local DESTDIR=

uninstall: ## Remove NewScid from user local environment (~/.local)
	@printf "$(BOLD)$(YELLOW)==> Uninstalling NewScid from $(HOME)/.local...$(RESET)\n"
	@rm -f $(HOME)/.local/bin/$(APP_NAME)
	@rm -f $(HOME)/.local/bin/newscid-tui
	@rm -f $(HOME)/.local/bin/newscid-import
	@rm -f $(HOME)/.local/bin/newscid-fairplay
	@rm -f $(HOME)/.local/bin/newscid-scout
	@rm -f $(HOME)/.local/share/applications/newscid.desktop
	@rm -f $(HOME)/.local/share/metainfo/org.newscid.NewScid.metainfo.xml
	@rm -f $(HOME)/.local/share/mime/packages/newscid.xml
	@rm -f $(HOME)/.local/share/man/man1/newscid.1
	@rm -f $(HOME)/.local/share/icons/hicolor/scalable/apps/newscid.svg
	@rm -rf $(HOME)/.local/share/licenses/$(APP_NAME)
	@for size in 16 32 48 64 128 256 512 1024; do \
		rm -f $(HOME)/.local/share/icons/hicolor/$${size}x$${size}/apps/newscid.png; \
	done
	@update-desktop-database $(HOME)/.local/share/applications 2>/dev/null || true
	@update-mime-database $(HOME)/.local/share/mime 2>/dev/null || true
	@gtk-update-icon-cache -q -t -f $(HOME)/.local/share/icons/hicolor 2>/dev/null || true
	@printf "$(BOLD)$(GREEN)✔ NewScid successfully uninstalled from $(HOME)/.local.$(RESET)\n"

clean-dist: ## Remove all packaged distribution artifacts in build/dist/ and staging
	@printf "$(BOLD)$(YELLOW)==> Cleaning distribution packages...$(RESET)\n"
	@rm -rf $(DIST_DIR) $(STAGING_DIR)
	@printf "$(BOLD)$(GREEN)✔ Distribution artifacts removed.$(RESET)\n"

clean: clean-dist ## Remove build artifacts, coverage outputs, and temporary files
	@printf "$(BOLD)$(YELLOW)==> Cleaning build artifacts...$(RESET)\n"
	@rm -rf build/bin coverage.out
	@rm -rf frontend/dist
	@printf "$(BOLD)$(GREEN)✔ Clean completed.$(RESET)\n"

