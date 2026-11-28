# cliai

> **A strictly offline, zero-API-key, zero-cloud-BS terminal wingman that never reads your source code—yet somehow knows exactly what you mean when you type `"revert last commit"`, `"find what's hogging port 8080"`, or fat-finger `git staus` and `doker ps`.**

[![Release](https://img.shields.io/github/v/release/hailuo1122/cliai-semantic?style=flat-square)](https://github.com/hailuo1122/cliai-semantic/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/hailuo1122/cliai-semantic/ci.yml?branch=main&style=flat-square)](https://github.com/hailuo1122/cliai-semantic/actions)
[![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS-blue?style=flat-square)](#platform-support-matrix)
[![Zero Cloud](https://img.shields.io/badge/Cloud%20LLM-0%20Tokens-brightgreen?style=flat-square)](#why-its-fast-private-and-weirdly-disciplined)

- Repository: [hailuo1122/cliai-semantic](https://github.com/hailuo1122/cliai-semantic)
- Upstream credit: [xjwm5685-ui/cliai](https://github.com/xjwm5685-ui/cliai)
- Community: [Linux.do](https://linux.do)
- 中文版 README: [README.md](./README.md)
- Changelog: [CHANGELOG.md](./CHANGELOG.md)

---

## Why Does This Exist?

Every terminal user eventually faces the same three existential crises:

1. *"I literally ran that magical `ss` / `lsof` / `Get-NetTCPConnection` one-liner yesterday. Where did it go?"*
2. *"I just want to undo my last commit or check who's camping on port 8080. Do I really need to open a browser, burn LLM tokens, and read a 4-paragraph essay?"*
3. *"I typed `doker ps` and `git staus`. Can my shell stop being passive-aggressive with `command not found` for five seconds?"*

`cliai` fixes terminal amnesia, typo-induced rage, and OS-switching brain fog.

It is **not** an autonomous command runner that YOLO-executes `rm -rf` behind your back. It is a **local-first, fast, context-aware command suggester**:

- **0 cloud LLMs, 0 API keys, 0 runtime network calls**: Works on airplanes, air-gapped networks, and corporate VPNs. Never reads your files and never ships your history anywhere.
- **Fast path + smart path**: Realtime inline ghost text stays millisecond-fast on deterministic rules; explicit queries and `Ctrl+G` unleash the pure-Go offline bilingual semantic engine on demand.
- **Actually cross-platform (not "Linux = Ubuntu")**: Windows speaks `winget`/PowerShell, macOS speaks `brew`/`open`/`vm_stat`/`launchctl`, and Linux auto-detects `apt`/`dnf`/`pacman`/`zypper`/`apk` plus `systemctl`/`journalctl`/`ss`.
- **Hands you the command, never pulls the trigger**: Destructive commands (`dd if=`, `diskutil eraseDisk`, `mkfs.*`, `rm -rf`, `shutdown`, etc.) are strictly tagged `danger` by deterministic rules—never disguised as harmless autocomplete.

---

## Show, Don't Tell

Type plain English, plain Chinese, or chaotic typos:

```bash
cliai predict "revert last commit"         # -> git revert HEAD
cliai predict "把刚改的提交了"               # -> git add -A && git commit -m "update"
cliai predict "check port 8080"            # Windows -> Get-NetTCPConnection | Linux -> ss -tulpn | macOS -> lsof -i :8080
cliai predict "run tests"                  # Go -> go test ./... | Rust -> cargo test | Node -> pnpm/npm test
cliai predict "install ripgrep"            # macOS -> brew | Arch -> pacman | Fedora -> dnf | Debian -> apt
cliai predict "git staus"                  # -> git status (typo rescued)
cliai predict "doker ps"                   # -> docker ps  (crisis averted)
```

Even better—in **`zsh` / `bash` / `fish`**, type a natural-language prompt directly on your command line and hit **`Ctrl+G`**. It expands right in place (without auto-executing) using offline semantic matching:

```text
$ check disk usage   <press Ctrl+G>
$ df -h              # ready for your Enter key
```

---

## One-Line Install

### Windows (PowerShell)

```powershell
iwr -useb https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install.ps1 | iex
```

Automatically detects `amd64`/`arm64`, verifies SHA256, installs to `%LOCALAPPDATA%\Programs\cliai`, updates your user `PATH`, imports local history to warm `semantic_cache.json`, and wires up `CliaiPredictor` + `csg`/`csi`/`csc`. Reopen your terminal and run `cliai selftest`.

> Want a lighter setup? Set `$env:CLIAI_SHELL_INTEGRATION = "HelpersOnly"` (just `csg`/`csi`/`csc`) or `"None"` (binary only) before running.

### Linux / macOS

```bash
# Auto-detect your current $SHELL (zsh / bash / fish) and set up integration + Ctrl+G:
curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | \
  env CLIAI_AUTO_ENABLE_SHELL=1 bash
```

Or pick your shell explicitly:

```bash
# Binary + semantic cache warmup only (~/.local/bin/cliai)
curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | bash

# zsh (inline ghost prediction + Ctrl+G semantic replace)
curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | env CLIAI_ENABLE_ZSH=1 bash

# bash (quick-accept + Ctrl+G semantic replace; honors macOS ~/.bash_profile)
curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | env CLIAI_ENABLE_BASH=1 bash

# fish (~/.config/fish/conf.d/cliai.fish + Ctrl+G semantic replace)
curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | env CLIAI_ENABLE_FISH=1 bash
```

### Debian / Ubuntu (APT Repo)

```bash
curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install.sh | \
  env CLIAI_INSTALL_PACKAGE=1 CLIAI_AUTO_ENABLE_SHELL=1 bash
```

### Build from Source (Pure Go, `CGO_ENABLED=0`)

```bash
git clone https://github.com/hailuo1122/cliai-semantic.git
cd cliai-semantic
CGO_ENABLED=0 go build -o cliai .
./cliai history import && ./cliai selftest
```

---

## Platform Support Matrix

| Capability | Windows | Linux | macOS |
| --- | --- | --- | --- |
| Static binaries (`CGO_ENABLED=0`) | `amd64` / `arm64` | `amd64` / `arm64` / `.deb` | `amd64` / `arm64` (Apple Silicon) |
| Package manager detection | `winget` | `apt` / `dnf` / `pacman` / `zypper` / `apk` / `brew` | `brew` |
| Native OS builtins & semantics | PowerShell cmdlets (`Get-NetTCPConnection`, `Get-PSDrive`, `explorer .`) | `systemctl`, `journalctl`, `ss`, `free -h`, `ip`, `xdg-open .` | `open .`, `vm_stat`, `top -l 1`, `launchctl`, `brew services`, `ifconfig` |
| Shell integration | PowerShell 7 inline predictor + 5.1 helpers | `zsh` ghost text / `bash` / `fish` + `Ctrl+G` | `zsh` ghost text / `bash` / `fish` + `Ctrl+G` |
| Native history parsing | PSReadLine | `zsh` (0x83 metafied UTF-8, timestamps, multiline), `bash`, `fish` | `zsh`, `bash`, `fish` (`$SHELL`, `ZDOTDIR`, `HISTFILE`, XDG) |
| Clipboard | `clip` | Wayland `wl-copy`, X11 `xclip`/`xsel`, WSL2 `clip.exe` | `pbcopy` |

---

## Daily Workflows & Shortcuts

- **`csg "<query>"`**: Show top 5 ranked suggestions with source, risk level, and explanation.
- **`csi "<query>"`**: Interactive picker that copies your choice to the clipboard and learns your preference.
- **`csc "<query>"`**: Output the single best command (with offline semantics enabled).
- **`Ctrl+G`** (`zsh` / `bash` / `fish`): Replace the current command-line buffer in place via `cliai predict --semantic --command-only`.
- **Inline accept keys**: PowerShell (`Alt+Right` / `Alt+Shift+Right`), `zsh` (`RightArrow` incl. tmux/iTerm2 app-mode or `Alt+Right`, `Alt+f` by word), `bash` (`Alt+Right`, `Alt+f`).

### Project-Aware Context Detection

Detects project roots upward without ever reading file contents:
- **Go** (`go.mod`), **Rust** (`Cargo.toml`), **Node / Bun** (`package.json`, `pnpm-lock.yaml`, `bun.lock`), **Python** (`pyproject.toml`, `requirements.txt`), **Make** (`Makefile`), **Docker**, and lightweight **Git** status metadata.

---

## Configuration & Environment Variables

| Config Key | Environment Variable | Default | Purpose |
| --- | --- | --- | --- |
| `semantic.enabled` | `CLIAI_SEMANTIC_ENABLED` | `true` | Enable/disable local offline semantic layer |
| `semantic.realtime_enabled` | `CLIAI_SEMANTIC_REALTIME` | `false` | Keep realtime keystroke completion on the millisecond fast path |
| `semantic.threshold` | `CLIAI_SEMANTIC_THRESHOLD` | `0.55` | Minimum cosine similarity (below threshold = no wild guessing) |
| `semantic.model_path` | `CLIAI_SEMANTIC_MODEL_PATH` | empty | Optional local static embeddings JSON or zero-CGO ONNX model |
| `semantic.model_sha256` | `CLIAI_SEMANTIC_MODEL_SHA256` | empty | Optional SHA256 integrity check for local model |
| — | `CLIAI_PACKAGE_MANAGER` | auto | Override package manager (`brew`/`apt`/`dnf`/`pacman`/`zypper`/`apk`/`winget`) |

Run `cliai selftest` (or `cliai selftest --json`) anytime to inspect your detected OS, shell, package manager, clipboard tool, and cache health.

---

## Why It's Fast, Private, and Weirdly Disciplined

1. **No hallucinations**: Semantics only recalls and reranks real candidates from your local history, built-in OS knowledge, templates, and project context.
2. **Deterministic safety**: `safe` / `caution` / `danger` risk labels are 100% rule-based—no semantic score can ever whitewash a destructive command.
3. **Secret hygiene**: History import automatically strips URLs, terminal output noise, and commands containing `Authorization`, `Bearer`, `password`, `api_key`, or `token`.

---

## Development & Tests

```bash
gofmt -w .
go vet ./...
go test -count=1 ./...
go test ./internal/predict -run ^$ -bench BenchmarkPredict
```

If `cliai` saved you from Googling the same `tar` or `lsof` flag for the 47th time, drop a Star or open an issue with your favorite weird natural-language prompts!
