# Configura Release Engineering & Packaging Guide

## 1. CI/CD Architecture (`.github/workflows/`)

- **`ci.yml` (`CI`)**: Runs on pull requests and pushes to `master`, `main`, `develop`, and `feat/**`. Uses read-only permissions (`contents: read`), checks `gofmt`, runs `go vet ./internal/configura/...`, `go test -race ./internal/configura/...`, `go test -count=1 ./...`, and builds Linux `amd64`/`arm64` binaries.
- **`nightly.yml` (`Nightly Build & Prerelease`)**: Runs nightly at `02:00 UTC`, on pushes to `master`, and on manual `workflow_dispatch`. Builds inside `debian:bookworm` for `amd64` and `arm64`, validates `.deb` packages (`dpkg-deb`, `lintian`, and `dpkg -i` / `dpkg -r` / `dpkg -P`), and updates the rolling `nightly` GitHub prerelease (`<base>-nightly.<YYYYMMDD>.g<commit>`).
- **`release.yml` (`Stable Release`)**: Triggered strictly by semantic version tags (`vX.Y.Z` or `vX.Y.Z-rc.N`) or manual `workflow_dispatch` with a validated tag. Builds, validates inside `debian:bookworm`, and publishes an immutable stable GitHub Release with generated release notes.

## 2. Creating a Stable Release Tag

```bash
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0
```

## 3. Installing Configura

### Stable Channel
```bash
# User-local install (~/.local/bin/configura, no root required)
curl -fsSL https://raw.githubusercontent.com/zesakain/configura/master/install.sh | bash -s -- --user

# System-wide install (Debian .deb or /usr/local/bin/configura)
curl -fsSL https://raw.githubusercontent.com/zesakain/configura/master/install.sh | sudo bash -s -- --system
```

### Nightly Channel
```bash
curl -fsSL https://raw.githubusercontent.com/zesakain/configura/master/install.sh | bash -s -- --nightly --user
```

### Update & Uninstall
```bash
./update.sh
./uninstall.sh          # preserves ~/.config/configura/ and ~/.local/share/configura/
```

### Installing a `.deb` Manually
```bash
sha256sum -c SHA256SUMS --ignore-missing
sudo apt-get install ./configura_<version>_amd64.deb
```

## 4. Building & Validating Locally

```bash
./scripts/build.sh
./scripts/package-deb.sh
./scripts/validate-release.sh
```
Artifacts are written to `dist/` (never committed to git).
