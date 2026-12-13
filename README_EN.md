# cliai

> **Offline, key-free, 2.7 MB single binary. Type what you mean, get the command.**

[![Release](https://img.shields.io/github/v/release/hailuo1122/cliai-semantic?style=flat-square)](https://github.com/hailuo1122/cliai-semantic/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/hailuo1122/cliai-semantic/ci.yml?branch=main&style=flat-square)](https://github.com/hailuo1122/cliai-semantic/actions)
[![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS-blue?style=flat-square)](#platform-support)
[![Zero Cloud](https://img.shields.io/badge/Cloud%20LLM-0%20Tokens-brightgreen?style=flat-square)](#why-its-so-restrained)

<p align="center">
  <img src="docs/demo.gif" alt="cliai demo: typo recovery, Ctrl+G converts a sentence into a command, direction-safe archive handling" width="100%">
</p>

- Repository: [hailuo1122/cliai-semantic](https://github.com/hailuo1122/cliai-semantic)
- Upstream credit: [xjwm5685-ui/cliai](https://github.com/xjwm5685-ui/cliai)
- 中文版 README: [README.md](./README.md)
- Changelog: [CHANGELOG.md](./CHANGELOG.md)

**What it is**: a local, offline command suggestor for your terminal. It remembers the flags you forgot, fixes the subcommand you mistyped, and adapts to your OS, distro and shell.

**What it costs**: nothing. No network calls, no source-code reading, no history upload, no tokens.

**Install**:

```bash
curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | bash
```

```powershell
iwr -useb https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install.ps1 | iex
```

Then run `cliai selftest` in a fresh shell.

---

## What it actually does

Real output below, produced on Linux/bash with **zero imported history**:

| You type | It answers |
| --- | --- |
| `cliai predict "把刚改的提交了"` | `git add -A && git commit -m "update"` |
| `cliai predict "撤回上次提交"` | `git reset --soft HEAD~1` |
| `cliai predict "查一下占用8080端口的进程"` | `ss -tulpn` (`Get-NetTCPConnection -State Listen` on Windows) |
| `cliai predict "跑一下单测"` | `go test ./...` |
| `cliai predict "看看哪个文件最占地方"` | `du -sh * \| sort -hr \| head -n 20` |
| `cliai predict "压缩一下这个文件夹"` | `tar -czvf archive.tar.gz .` |
| `cliai predict "把这堆容器全停了"` | `docker stop $(docker ps -q)` |
| `cliai predict "git staus"` | `git status` |
| `cliai predict "doker ps"` | `docker ps` |

Chinese input is first-class, but English works the same way ("find large files", "revert last commit", "check disk usage").

In `zsh` / `bash` / `fish`, hit **`Ctrl+G`** to replace the sentence you just typed in-place with the matching command (never auto-executed).

---

## Why it's so restrained

1. **Never generates, only retrieves.** The semantic layer reranks a local command catalog, so it cannot hallucinate a tool you do not have.
2. **Risk labels come from deterministic rules**, never from a similarity score. `safe` / `caution` / `danger` cannot be talked down by a confident embedding.
3. **Direction is guaranteed.** "Compress this folder" will never return `tar -x`; "stop the containers" will never return `docker ps`. There is a dedicated gate plus regression tests (`TestDirectionConflict`).

It also deliberately refuses to suggest destructive commands such as `rm -rf`. Dangerous commands are only surfaced, flagged red, when they already exist in your own history.

---

## How it compares

| | cliai | atuin | thefuck | GitHub Copilot CLI |
| --- | --- | --- | --- | --- |
| Needs network | **No** | No (sync optional) | No | **Yes** |
| Needs subscription/tokens | **No** | No | No | Copilot subscription |
| Natural-language input | **Yes (zh + en)** | No | No | Partial (model-dependent) |
| Distro/shell-aware commands | **Yes** (apt/dnf/pacman/zypper/apk/brew/winget) | No | Partial | Partial |
| Install shape | single static binary | binary + local DB | Python package | Node package |
| Primary job | offline command suggestion | history search & sync | last-command correction | cloud agent |

Not competitors: `atuin` owns history, `cliai` owns "how do I write this command".

---

## Numbers

Measured on one Linux box (AMD EPYC / Go 1.25 / `CGO_ENABLED=0`):

| Metric | Value |
| --- | --- |
| Binary size | **2.7 MB** (`-trimpath -ldflags "-s -w"`) |
| Dependencies | **0** (no `require` in `go.mod`) |
| Rule prediction (in-process) | **0.43 ms** |
| End-to-end CLI call | **22–24 ms** |
| Realtime completion, 20k history entries | **23 ms** (one `stat()` replaces a full history parse; was 122–133 ms before v0.4) |
| Semantic cache on disk | **36 KB** |

---

## Three things it will not pretend

1. **The built-in "semantic" layer is not a neural net.** It is a 54-axis bilingual concept dictionary plus character n-gram hashing — pure Go, zero deps, sub-millisecond. It is accurate for covered phrasings and honest enough to return nothing for unseen ones. You can attach a real `bge-small-zh` / `multilingual-e5-small` ONNX model (Windows only, bring your own `onnxruntime.dll`).
2. **Retrieval, not generation.** If a command is not in the catalog, it will not invent it.
3. **The phrase table is the ceiling.** Unknown slang yields nothing. The table lives in `internal/semantic/builtin_embedder.go`; PRs adding phrasings are welcome.

---

## Platform support

| Capability | Windows | Linux | macOS |
| --- | --- | --- | --- |
| Static binary | amd64 / arm64 | amd64 / arm64 / `.deb` | amd64 / arm64 |
| Package manager | `winget` | `apt` / `dnf` / `pacman` / `zypper` / `apk` / `brew` | `brew` |
| System commands | `Get-NetTCPConnection` / `Get-PSDrive` / `Get-Service` | `systemctl` / `journalctl` / `ss` / `free -h` / `ip` | `lsof` / `vm_stat` / `launchctl` |
| Shell integration | PowerShell 7 native predictor | `zsh` / `bash` / `fish` + `Ctrl+G` | same as Linux |

---

## Common commands

```bash
cliai predict "查端口"                      # normal prediction (local semantics on)
cliai predict --interactive "查端口"         # pick and copy to clipboard
cliai predict --command-only "看内存"        # single command for scripts
cliai predict --no-semantic "git st"        # rules only
cliai predict --debug "看看改了啥"           # score breakdown
cliai history import                        # import shell history + warm cache
cliai shell install zsh|bash|fish|powershell
cliai config show
cliai selftest [--json]
```

Shortcuts installed with shell integration: `csg` (list), `csi` (interactive), `csc` (single command), `Ctrl+G` (in-place replace).

---

## Install details

| Method | Command |
| --- | --- |
| Linux / macOS binary | `curl -fsSL .../install-unix.sh \| bash` |
| With shell integration | `curl -fsSL .../install-unix.sh \| env CLIAI_AUTO_ENABLE_SHELL=1 bash` |
| Debian / Ubuntu (APT repo) | `curl -fsSL .../install.sh \| env CLIAI_INSTALL_PACKAGE=1 bash` |
| Go | `go install github.com/hailuo1122/cliai-semantic@latest` |
| From source | `git clone ... && cd cliai-semantic && CGO_ENABLED=0 go build -o cliai .` |

> Piping a script from the `main` branch means trusting whatever that branch contains at the moment you run it. If you care about supply chain, read the script first, or use `go install` / the SHA256-verified static binaries from Releases.

---

## Development

```bash
gofmt -l .
go vet ./...
go test -count=1 ./...
```

Every example printed in this README is guarded by `internal/predict/readme_examples_test.go`: if a documented example stops reproducing, CI fails. See [CONTRIBUTING.md](./CONTRIBUTING.md).

---

[hailuo1122/cliai-semantic](https://github.com/hailuo1122/cliai-semantic) · [中文说明](./README.md) · [CHANGELOG](./CHANGELOG.md)

If it saves you three trips to a search engine, a star is the cheapest way to say thanks. Better still: open an issue with the sentence it failed to understand.
