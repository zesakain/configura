# Building and Validating Debian Packages for Configura

## Prerequisites

- Go toolchain (`CGO_ENABLED=0` static cross-compilation)
- Standard archive tools (`tar`, `gzip`, `ar` from binutils) or `dpkg-deb` (Debian/Ubuntu)
- Optional: `lintian` (Debian/Ubuntu)

## Build `.deb` Packages (`amd64` and `arm64`)

```bash
./tools/build-deb.sh
```

Artifacts are written to `dist/`:
- `dist/configura_<version>_amd64.deb`
- `dist/configura_<version>_arm64.deb`
- `dist/SHA256SUMS`

## Installed Paths

- `/usr/bin/configura`
- `/usr/share/doc/configura/` (`copyright`, `changelog.Debian.gz`, `README.md`)
- `/usr/share/man/man1/configura.1.gz`
- `/usr/share/applications/configura.desktop`
- `/usr/share/bash-completion/completions/configura`

User state remains strictly per-user under `~/.config/configura/`, `~/.local/share/configura/`, and `~/.cache/configura/`.

## Validation

On Debian/Ubuntu:
```bash
dpkg-deb --info dist/configura_<version>_amd64.deb
dpkg-deb --contents dist/configura_<version>_amd64.deb
lintian dist/configura_<version>_amd64.deb
```
