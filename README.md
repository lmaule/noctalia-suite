# Noctalia Suite installer

A full-screen terminal installer for Noctalia, Umbriel, Luciole and Noctalia Greeter, with an optional terminal emulator (ghostty, kitty or alacritty).

    curl -fsSL https://raw.githubusercontent.com/lmaule/noctalia-suite/main/install.sh | sudo sh

Supported: latest Arch (official repos) and Fedora (Terra repo), plus derivatives detected via `ID_LIKE`. Packages are never built from source.

Flags: `--dry-run` (print commands only), `--rollback` (restore the previous display manager).

Development: `go test ./... && go run ./cmd/noctalia-install --dry-run`

Release binaries must be published as `noctalia-install-linux-{amd64,arm64}` with a `checksums.txt` (not set up yet).
