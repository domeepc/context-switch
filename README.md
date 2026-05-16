# context-switch

Small CLI to define **named environment contexts** (sets of `KEY=value` pairs) in `~/.context-switch.yaml`, switch the active set by writing a `.env` in the current directory, and manage contexts with `add`, `update`, `delete`, and `list`.

## Install

### From GitHub Releases (Linux / macOS / Windows)

Each [release](https://github.com/domeepc/context-switch/releases) publishes archives and a checksum file built with [GoReleaser](https://goreleaser.com/):

| OS        | Archive |
|-----------|---------|
| Linux     | `context-switch_<tag>_linux_amd64.tar.gz` or `_linux_arm64.tar.gz` (`<tag>` is e.g. `v0.1.0`) |
| macOS     | `context-switch_<tag>_darwin_amd64.tar.gz` or `_darwin_arm64.tar.gz` |
| Windows   | `context-switch_<tag>_windows_amd64.zip` (contains `context-switch.exe`) |

Extract the binary and place it on your `PATH`.

### Install from GitHub releases (script)

Requires `curl` and `jq`. Installs the latest release binary to `~/.local/bin` by default:

```sh
curl -fsSL https://raw.githubusercontent.com/domeepc/context-switch/master/scripts/install.sh | sh
```

Override install location:

```sh
curl -fsSL https://raw.githubusercontent.com/domeepc/context-switch/master/scripts/install.sh | INSTALL_PREFIX=/usr/local/bin sh
```

Override repo (forks):

```sh
INSTALL_REPO=you/context-switch curl -fsSL https://raw.githubusercontent.com/you/context-switch/main/scripts/install.sh | sh
```

### Go install

```sh
go install github.com/domeepc/context-switch@latest
```

## Usage (quick)

```text
context-switch              # interactive picker → writes .env
context-switch use          # same
context-switch add <name> --var KEY=value
context-switch update [name] --var KEY=value
context-switch list
context-switch delete <name>
```

Shell completion: `context-switch completion bash|zsh|fish` (see `--help` on the root command).

## Development

```sh
go build -o context-switch .
./context-switch --help
```

## Releasing

Tag a semantic version; GitHub Actions runs GoReleaser and attaches binaries to a GitHub Release:

```sh
git tag v0.1.0
git push origin v0.1.0
```
