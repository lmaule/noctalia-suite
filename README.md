# Noctalia Suite installer

A full-screen terminal installer for Noctalia, Umbriel, Luciole and Noctalia Greeter, with an optional terminal emulator (ghostty, kitty or alacritty).

    curl -fsSL https://raw.githubusercontent.com/lmaule/noctalia-suite/main/install.sh | sudo sh

Supported: latest Arch (all packages in official `extra`) and Fedora 44+ (`noctalia`, kitty and alacritty from Fedora; `luciole`, `umbriel`, `noctalia-greeter` and `ghostty` from Terra). Packages are never built from source.

Flags: `--dry-run` (print commands only), `--rollback` (restore the previous display manager).

Development: `go test ./... && go run ./cmd/noctalia-install --dry-run`

Release binaries must be published as `noctalia-install-linux-{amd64,arm64}` with a `checksums.txt` (not set up yet).

Releases: push a tag like `v0.1.0`; the `release` workflow builds both binaries plus `checksums.txt` and publishes them.
