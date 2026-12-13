# cliai

> **断网也能跑、不要 API Key、2.7 MB 单文件。用中文说人话，终端把它变成命令。**

[![Release](https://img.shields.io/github/v/release/hailuo1122/cliai-semantic?style=flat-square)](https://github.com/hailuo1122/cliai-semantic/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/hailuo1122/cliai-semantic/ci.yml?branch=main&style=flat-square)](https://github.com/hailuo1122/cliai-semantic/actions)
[![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS-blue?style=flat-square)](#平台支持)
[![Zero Cloud](https://img.shields.io/badge/Cloud%20LLM-0%20Tokens-brightgreen?style=flat-square)](#它为什么这么克制)

<p align="center">
  <img src="docs/demo.gif" alt="cliai demo：手滑纠错、Ctrl+G 说人话变命令、压缩方向不会反" width="100%">
</p>

**它是什么**：本地离线的终端命令建议器。敲不出的命令、记不住的参数、手滑打错的子命令，它给你查出来。

**它要什么**：什么都不用。不发网络请求、不读你的源码内容、不上传历史记录、不消耗任何 Token。

**装上它**：

```bash
# Linux / macOS（只装二进制）
curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | bash
```

```powershell
# Windows（PowerShell 7）
iwr -useb https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install.ps1 | iex
```

装完重开一个终端，`cliai selftest` 看绿灯。

---

## 一眼看懂

下面每一条都是在 Linux/bash、**没有导入任何历史记录**的干净环境里跑出来的真实输出：

| 你敲的 | 它给的回 |
| --- | --- |
| `cliai predict "把刚改的提交了"` | `git add -A && git commit -m "update"` |
| `cliai predict "撤回上次提交"` | `git reset --soft HEAD~1` |
| `cliai predict "查一下占用8080端口的进程"` | `ss -tulpn`（Windows 上是 `Get-NetTCPConnection -State Listen`） |
| `cliai predict "跑一下单测"` | `go test ./...` |
| `cliai predict "看看哪个文件最占地方"` | `du -sh * \| sort -hr \| head -n 20` |
| `cliai predict "压缩一下这个文件夹"` | `tar -czvf archive.tar.gz .` |
| `cliai predict "解压这个压缩包"` | `unzip` |
| `cliai predict "把这堆容器全停了"` | `docker stop $(docker ps -q)` |
| `cliai predict "服务起不来了看下日志"` | `journalctl -xe --no-pager -n 50` |
| `cliai predict "git staus"` | `git status`（治手滑） |
| `cliai predict "doker ps"` | `docker ps`（顺手抢救） |

想把“说人话”直接用在命令行里：`zsh` / `bash` / `fish` 里敲完人话按 **`Ctrl+G`**，光标前的内容当场替换成命令（不自动回车）。

```text
$ 查一下占用8080端口的进程  <按 Ctrl+G>
$ ss -tulpn
```

---

## 它为什么这么克制

1. **三不原则**：不发网络请求、不读源码内容、不凭空生成命令。语义层只对**本地已有的候选池**做召回和重排，它没法幻觉出一条你没装过的工具。
2. **风险标注 100% 来自确定性规则**，不给概率模型碰。`safe` / `caution` / `danger` 三档只由规则判定，语义相似度再高也洗不白一条危险命令。
3. **方向不会反**。这是终端补全最容易出人命的地方：你说“压缩”，它绝不会给你 `tar -x`；你说“把容器停了”，它绝不会给你 `docker ps`。这条有专门的 gate 和回归测试（`TestDirectionConflict`）。

需要说明的是：**它不会主动推荐 `rm -rf` 这类删除命令**。危险命令只在你自己的历史记录里出现过时才会被标红提醒，不会由它凭空递到你手边。

---

## 它和其它工具不一样在哪

| | cliai | atuin | thefuck | GitHub Copilot CLI |
| --- | --- | --- | --- | --- |
| 需要联网 | **否** | 否（同步可选） | 否 | **是** |
| 需要订阅 / Token | **否** | 否 | 否 | 需要 Copilot 订阅 |
| 中文口语直接说 | **是** | 否 | 否 | 部分（取决于模型） |
| 按发行版 / Shell 换命令 | **是**（apt/dnf/pacman/zypper/apk/brew/winget） | 否 | 部分 | 部分 |
| 安装形态 | 单个静态二进制 | 二进制 + 本地库 | Python 包 | Node 包 |
| 主要定位 | 离线命令建议 | 历史搜索与同步 | 上一条命令纠错 | 云端 Agent |

不是替代关系：`atuin` 管历史，`cliai` 管“这条命令到底怎么写”。

---

## 有多快、有多小

在同一台 Linux 机器（AMD EPYC / Go 1.25 / `CGO_ENABLED=0`）上实测：

| 指标 | 数值 | 说明 |
| --- | --- | --- |
| 二进制体积 | **2.7 MB** | `-trimpath -ldflags "-s -w"` |
| 依赖 | **0** | `go.mod` 里没有一行 require |
| 规则预测（进程内） | **0.43 ms** | `BenchmarkPredict` |
| 端到端 CLI 调用 | **22–24 ms** | 含进程启动、配置与项目探测 |
| 20,000 条历史下的实时补全 | **23 ms** | 缓存命中时用一次 `stat()` 取代整文件解析（v0.4 修复，此前为 122–133 ms） |
| 语义缓存体积 | **36 KB** | 增量落盘，模型 ID + 维度 + 文本哈希三重校验 |

---

## 三个不吹牛的地方

1. **内置的“语义”不是神经网络**。它是 54 维人工概念词典 + 字符 n-gram 哈希投影，纯 Go、零依赖、亚毫秒。词典覆盖的说法很准，完全没见过的新说法会空手而归。想要真向量可以挂 `bge-small-zh` / `multilingual-e5-small` 的 ONNX 模型（目前仅 Windows，需自备 `onnxruntime.dll`）。
2. **它只检索，不生成**。候选池里没有的命令，它想不出来——这是刻意的，也是它敢说自己不会幻觉的原因。
3. **词表是它的天花板**。你说“这破服务又抽风了”，它可能一句话都不给；你说“服务起不来了看下日志”，它就知道你要 `journalctl`。词表在 `internal/semantic/builtin_embedder.go`，欢迎 PR 加说法。

---

## 平台支持

| 能力 | Windows | Linux | macOS |
| --- | --- | --- | --- |
| 静态二进制（`CGO_ENABLED=0`） | amd64 / arm64 | amd64 / arm64 / `.deb` | amd64 / arm64 |
| 包管理器识别 | `winget` | `apt` / `dnf` / `pacman` / `zypper` / `apk` / `brew` | `brew` |
| 系统命令 | `Get-NetTCPConnection` / `Get-PSDrive` / `Get-Service` | `systemctl` / `journalctl` / `ss` / `free -h` / `ip` | `lsof` / `vm_stat` / `launchctl` / `brew services` |
| Shell 集成 | PowerShell 7 原生灰字预测 | `zsh` 灰字 / `bash` / `fish` + `Ctrl+G` | 同 Linux |
| 历史解析 | PSReadLine | `zsh`（含 metafied）/ `bash` / `fish` | 同 Linux |

---

## 常用命令

```bash
cliai predict "查端口"                     # 常规预测（默认开启本地语义）
cliai predict --interactive "查端口"        # 交互选择 + 复制到剪贴板
cliai predict --command-only "看内存"       # 只输出一条命令（脚本/管道用）
cliai predict --no-semantic "git st"       # 纯规则快路径
cliai predict --debug "看看改了啥"          # 看打分明细：rule / semantic / similarity / feedback

cliai history import                       # 导入当前 Shell 历史并预热向量缓存
cliai shell install zsh|bash|fish|powershell # 安装 Shell 集成
cliai config show                          # 查看配置
cliai config set semantic.threshold 0.55   # 语义阈值（太保守调低，太激进调高）
cliai selftest [--json]                    # 一键体检
```

四个快捷方式（装完 Shell 集成自带）：`csg "需求"` 列表、`csi "需求"` 交互选、`csc "需求"` 直出、`Ctrl+G` 原地替换。

---

## 安装细节

| 方式 | 命令 |
| --- | --- |
| Linux / macOS 二进制 | `curl -fsSL .../install-unix.sh \| bash` |
| 顺手配好 Shell 集成 | `curl -fsSL .../install-unix.sh \| env CLIAI_AUTO_ENABLE_SHELL=1 bash` |
| Debian / Ubuntu（APT 源） | `curl -fsSL .../install.sh \| env CLIAI_INSTALL_PACKAGE=1 bash` |
| Go 安装 | `go install github.com/hailuo1122/cliai-semantic@latest` |
| 源码编译 | `git clone ... && cd cliai-semantic && CGO_ENABLED=0 go build -o cliai .` |

> 从 `main` 分支的脚本管道执行等于信任这个仓库随时可能变的内容。在意供应链安全的话，建议先下载脚本读一遍，或直接用 `go install` / Release 里的静态二进制 + SHA256。

---

## 配置

| 配置项 | 环境变量 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `semantic.enabled` | `CLIAI_SEMANTIC_ENABLED` | `true` | 开启本地离线语义层 |
| `semantic.realtime_enabled` | `CLIAI_SEMANTIC_REALTIME` | `false` | 实时按键预测也走语义（默认关闭以保毫秒手感） |
| `semantic.threshold` | `CLIAI_SEMANTIC_THRESHOLD` | `0.55` | 语义最低相似度 |
| `semantic.model_path` | `CLIAI_SEMANTIC_MODEL_PATH` | 空 | 自定义本地模型（静态 JSON 或 ONNX） |
| `semantic.model_sha256` | `CLIAI_SEMANTIC_MODEL_SHA256` | 空 | 模型 SHA256 校验，防篡改 |
| — | `CLIAI_PACKAGE_MANAGER` | 自动检测 | 强行指定包管理器 |

---

## 本地开发

```bash
gofmt -l .
go vet ./...
go test -count=1 ./...
go test ./internal/predict -run ^$ -bench BenchmarkPredict
```

目录结构与测试策略见 [CONTRIBUTING.md](./CONTRIBUTING.md)。README 里出现的每一条示例都由 `internal/predict/readme_examples_test.go` 守着——示例跑不通，CI 直接红。

## 卸载

删二进制（Windows `%LOCALAPPDATA%\Programs\cliai`，Unix `~/.local/bin/cliai`）、删配置目录（`%APPDATA%\cliai` 或 `~/.config/cliai`），再删掉 shell 配置里 `# >>> cliai ... >>>` 到 `# <<< cliai ... <<<` 之间的块即可。

---

项目仓库：[hailuo1122/cliai-semantic](https://github.com/hailuo1122/cliai-semantic) · 英文说明：[README_EN.md](./README_EN.md) · 更新日志：[CHANGELOG.md](./CHANGELOG.md) · 致敬上游：[xjwm5685-ui/cliai](https://github.com/xjwm5685-ui/cliai)

如果它帮你省下过哪怕三次切出去查命令的时间，点个 Star 是最直接的鼓励；更欢迎来 [Issues](https://github.com/hailuo1122/cliai-semantic/issues) 扔一句“我就是这么说的，它没懂”，那是最有价值的反馈。
