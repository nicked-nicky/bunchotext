<p align="center">
  <img src="./docs/icon.svg" alt="bunchotext logo" height="200">
</p>

<p align="center">
  <a href="https://go.dev/dl/"><img src="https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white" alt="Go Version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="License: MIT"></a>
  <a href="https://github.com/nicked-nicky/bunchotext/graphs/contributors"><img src="https://img.shields.io/github/contributors/nicked-nicky/bunchotext?color=success&logo=github" alt="Contributors"></a>
</p>

**bunchotext** bundles your source files into a single text document, optimized for pasting into LLMs. Each file gets a clear path header, and noise like `.git`, `node_modules`, and lock files is skipped by default.

## Installation

### Pre-built binaries

Download from the [Releases page](https://github.com/nicked-nicky/bunchotext/releases):

| Platform | Asset |
| --- | --- |
| Linux (amd64) | `bunchotext-linux-amd64` |
| macOS (Intel) | `bunchotext-darwin-amd64` |
| macOS (Apple Silicon) | `bunchotext-darwin-arm64` |
| Windows (amd64) | `bunchotext-windows-amd64.exe` |

```bash
# Linux
curl -L -o bunchotext https://github.com/nicked-nicky/bunchotext/releases/latest/download/bunchotext-linux-amd64
chmod +x bunchotext && sudo mv bunchotext /usr/local/bin/

# macOS (Apple Silicon) — use bunchotext-darwin-amd64 on Intel
curl -L -o bunchotext https://github.com/nicked-nicky/bunchotext/releases/latest/download/bunchotext-darwin-arm64
chmod +x bunchotext && sudo mv bunchotext /usr/local/bin/
```

### Go install

```bash
go install github.com/nicked-nicky/bunchotext/cmd/bunchotext@latest
```

### Build from source

```bash
git clone https://github.com/nicked-nicky/bunchotext.git
cd bunchotext
go build -o bunchotext ./cmd/bunchotext
```

Requires Go 1.21+. `make build` and `make install` work too.

## Usage

```bash
bunchotext [command] [flags]
```

| Command | Description |
| --- | --- |
| `bunchotext -t go` | Bundle files of one type (`-t` required) |
| `bunchotext auto` | Detect the dominant file type and bundle it |
| `bunchotext all` | Bundle all text files |

**Global flags:** `-d, --dir` (default `.`), `-o, --output` (default `output.txt`), `--no-ignore-dirs`

**Basic mode:** `-t, --type` chooses the preset (`go`, `py`, `js`, `ts`, `json`)

**All mode:** `--gitignore` respects `.gitignore`, `--no-ignore-generated` includes lock/generated files

```bash
bunchotext -t go -o go_context.txt
bunchotext -d ./src -t py -o python_bundle.txt
bunchotext auto -o detected.txt
bunchotext all --gitignore -o full_backup.txt
bunchotext all --no-ignore-dirs -o everything.txt
```

Output format:

```text
=========================
# internal/core/config.go
=========================

package core
...
```

## Supported file types

| Preset | Extensions |
| --- | --- |
| `go` | `.go`, `.mod`, `.sum` |
| `py` | `.py`, `.pyw`, `.ipynb` |
| `js` | `.js`, `.jsx`, `.mjs`, `.cjs` |
| `ts` | `.ts`, `.tsx`, `.d.ts` |
| `json` | `.json`, `.jsonc` |

## License

MIT — see [LICENSE](LICENSE).
