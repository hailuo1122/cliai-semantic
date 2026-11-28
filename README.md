# cliai

`cliai` 是一个跨平台、本地优先的命令预测与补全工具，运行在 Windows、Linux、macOS，并为 PowerShell、zsh、bash 提供不同程度的补全体验。

它不是命令执行器，而是“更懂当前终端上下文”的命令建议器：

- 结合本地历史、内置规则、自然语言模板、项目上下文与轻量本地语义理解生成并重排候选
- 记录你实际接受过的候选，让后续排序逐渐更贴近个人习惯
- 标记候选风险级别（严格基于规则），避免把高风险命令伪装成普通补全
- 保持本地离线工作流，零云端 LLM / API Key / 网络请求，不上传任何历史、命令或文件内容

当前仓库：

- 项目主页：[hailuo1122/cliai-semantic](https://github.com/hailuo1122/cliai-semantic)
- 上游项目：[xjwm5685-ui/cliai](https://github.com/xjwm5685-ui/cliai)
- 社区友链：[Linux.do](https://linux.do)
- 英文说明：[README_EN.md](./README_EN.md)
- 发布说明：[RELEASE.md](./docs/RELEASE.md)
- 发布说明草稿：[RELEASE_NOTES_DRAFT.md](./docs/RELEASE_NOTES_DRAFT.md)
- 发布清单：[RELEASE_CHECKLIST.md](./docs/RELEASE_CHECKLIST.md)

## 典型效果

```powershell
cliai predict "git st"
cliai predict "安装 vscode"
cliai predict "启动"
cliai predict --cwd D:\code\my-go-app "run tests"
cliai predict --interactive "进入 src"
```

常见结果：

- `git st` -> `git status`
- `安装 vscode` -> `winget install vscode`
- Node 项目里的 `启动` -> `pnpm dev` 或 `npm run dev`
- Go 项目里的 `run tests` -> `go test ./...`
- 当前目录存在 `src` 时，`进入 src` -> `Set-Location .\src`

## 主要特性

- 本地预测：规则优先（Rule-First）+ 轻量本地离线语义兜底/重排，仅从已有规则/模板/历史候选中召回，不生成任意新命令
- 自然语言与容错：支持中英文同义表达（如“把刚改的提交了”、“看看改了啥”、“撤回上次提交”、“查一下占用8080端口的进程”、“find large files”）以及常见拼写容错（如 `git staus`、`doker ps`）
- 项目与轻量 Git 感知：识别 `Go`、`Node`、`Python`、`Docker`、`Git` 及轻量 `git status` 元数据（仅分支/状态计数与相对路径，绝不读取文件内容）
- 快慢路径隔离：实时灰字补全（`predictor serve`、`--command-only` / `--realtime`）默认关闭语义以保证毫秒级延迟；显式 `cliai predict` / `--interactive` 默认开启本地语义理解
- 历史增强：读取 PowerShell、bash、zsh、fish 历史和本地缓存，导入与反馈接受时增量更新语义向量缓存（`semantic_cache.json`）
- 反馈学习：对被你接受过的命令持续加权
- 风险提示：严格基于规则标记 `safe`、`caution`、`danger`，语义层永远不能降级高风险命令
- 多种输出：表格、JSON、仅输出命令、交互式选择、复制到剪贴板、`--debug` 完整分项打分
- 多 shell 集成：PowerShell 实时灰字预测，zsh 原生灰字预测，bash 快捷接受预测

## 支持矩阵

| 能力 | Windows | Linux | macOS |
| --- | --- | --- | --- |
| 核心 CLI 构建与运行 | 已支持 | 已支持 | 已支持 |
| `history import` 默认路径 | PowerShell | bash/zsh/fish/pwsh | zsh/bash/pwsh |
| `predict` / `selftest` / `config` | 已支持 | 已支持 | 已支持 |
| GitHub Release 产物 | zip | tar.gz / `.deb` | tar.gz |
| 安装脚本 | `install.ps1` | `install.sh` / `install-unix.sh` | `install-unix.sh` |
| 实时预测 | PowerShell 原生支持 | `zsh` 原生灰字，`bash` 快捷接受，`pwsh` 可用 | `zsh` 原生灰字，`bash` 快捷接受，`pwsh` 可用 |

## 当前边界

- 工具只负责建议、展示、复制和学习，不会自动执行命令
- Linux/macOS/WSL2 推荐使用 `zsh` 获得最接近 PowerShell 的灰字体验
- `bash` 当前重点是“快速接受预测”，不是完整灰字渲染
- 项目上下文识别是轻量规则检测，不是完整语义分析器
- 反馈学习依赖本地历史和接受记录，第一次使用时效果会更基础

## 快速开始

### 源码构建

```powershell
git clone https://github.com/hailuo1122/cliai-semantic.git
cd cliai-semantic
go build -o .\bin\cliai.exe .
```

Windows PowerShell：

```powershell
.\bin\cliai.exe history import
.\bin\cliai.exe predict "安装 vscode"
.\bin\cliai.exe shell install powershell
```

Linux / macOS：

```bash
go build -o ./bin/cliai .
./bin/cliai history import
./bin/cliai predict "run tests"
./bin/cliai shell install zsh
```

## 安装

### Windows 一键安装（PowerShell）

默认一键安装（自动下载最新 Release、校验 SHA256、写入用户 `PATH`、导入本地历史并预热语义向量缓存、安装 PowerShell 预测集成）：

```powershell
iwr -useb https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install.ps1 | iex
```

安装完成后新开一个终端，即可验证：

```powershell
cliai selftest
cliai predict "把刚改的提交了"
cliai predict "撤回上次提交"
```

常用可选参数（通过环境变量在执行前设置）：

- **只安装 `csg` / `csi` / `csc` helper**，不安装完整预测器模块：
  ```powershell
  $env:CLIAI_SHELL_INTEGRATION = "HelpersOnly"
  iwr -useb https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install.ps1 | iex
  ```
- **仅安装二进制**（跳过 Shell 集成和历史导入）：
  ```powershell
  $env:CLIAI_SHELL_INTEGRATION = "None"
  $env:CLIAI_SKIP_HISTORY_IMPORT = "1"
  iwr -useb https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install.ps1 | iex
  ```
- **安装指定版本或自定义安装目录 / 仓库**：
  ```powershell
  $env:CLIAI_VERSION = "v0.3.0"
  $env:CLIAI_INSTALL_DIR = "D:\Tools\cliai"
  iwr -useb https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install.ps1 | iex
  ```
- **安装时一并写入本地语义配置**（例如自定义阈值、开启实时语义或绑定本地 ONNX 模型与 SHA256）：
  ```powershell
  $env:CLIAI_SEMANTIC_THRESHOLD = "0.55"
  $env:CLIAI_SEMANTIC_REALTIME = "false"
  # 可选：指定已下载的本地模型目录与 SHA256
  # $env:CLIAI_SEMANTIC_MODEL_PATH = "D:\models\bge-small-zh-v1.5"
  # $env:CLIAI_SEMANTIC_MODEL_SHA256 = "<64-char-sha256-hex>"
  iwr -useb https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install.ps1 | iex
  ```

### Linux / macOS 通用一键安装（推荐）

自动识别 OS（Linux / macOS）与架构（`x86_64` / `ARM64`），下载最新 GitHub Release 并校验 SHA256，安装到 `~/.local/bin/cliai`，自动导入历史并预热语义缓存：

```bash
curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | bash
```

如果 `~/.local/bin` 尚未在 `PATH` 中，将其加入 shell 配置后，按需启用对应 shell 集成：

- **一步完成安装 + 启用 `zsh` 原生灰字预测**（Linux / macOS / WSL2 推荐）：
  ```bash
  curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | \
    env CLIAI_ENABLE_ZSH=1 bash
  exec zsh
  ```
- **一步完成安装 + 启用 `bash` 快捷接受预测**：
  ```bash
  curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | \
    env CLIAI_ENABLE_BASH=1 bash
  source ~/.bashrc
  ```
- **一步完成安装 + 启用 `fish` 集成（含 `Ctrl+G` 语义替换与 `csg`/`csi`/`csc`）**：
  ```bash
  curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | \
    env CLIAI_ENABLE_FISH=1 bash
  ```
- **自动识别当前 `$SHELL` 并启用集成**（自动匹配 `zsh` / `bash` / `fish`）：
  ```bash
  curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | \
    env CLIAI_AUTO_ENABLE_SHELL=1 bash
  ```
- **指定版本、安装目录或本地语义参数**：
  ```bash
  curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | \
    env CLIAI_VERSION=v0.3.1 CLIAI_INSTALL_BIN_DIR="$HOME/.local/bin" CLIAI_SEMANTIC_THRESHOLD=0.55 CLIAI_ENABLE_ZSH=1 bash
  ```

### Linux 通过 apt 安装（Debian / Ubuntu）

先添加软件源：

```bash
curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install.sh | bash
```

再安装：

```bash
sudo apt update
sudo apt install cliai
```

一步完成 apt 源、`cliai`、`zsh` 安装、历史导入与 zsh 集成：

```bash
curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install.sh | \
  env CLIAI_INSTALL_PACKAGE=1 CLIAI_INSTALL_ZSH=1 CLIAI_ENABLE_ZSH=1 bash
exec zsh
```

安装完成后，也可手动启用对应 shell 集成：

```bash
cliai shell install zsh                # zsh 原生灰字预测 + Ctrl+G 语义替换
cliai shell install bash               # bash 快捷接受预测 + Ctrl+G 语义替换（macOS 自动适配 ~/.bash_profile）
cliai shell install fish               # fish 集成（写入 ~/.config/fish/conf.d/cliai.fish）
cliai shell install powershell         # pwsh 预测器集成
cliai shell install powershell-helpers # 仅 pwsh helper（csg/csi/csc）
```

Linux / macOS 深度适配亮点：

- **多包管理器自动识别**：macOS 自动使用 `brew`（含 `brew list` / `brew services list` / `brew cleanup`）；Linux 自动检测 `apt`、`dnf`、`pacman`、`zypper`、`apk` 或 Linuxbrew，也可通过 `CLIAI_PACKAGE_MANAGER` 手动覆盖
- **OS 原生运维命令与语义理解**：Linux 推荐 `systemctl`、`journalctl`、`ss -tulpn`、`free -h`、`ip -brief addr`、`xdg-open .`；macOS 推荐 `open .`、`vm_stat`、`top -l 1`、`launchctl list`、`brew services list`、`ifconfig`
- **行内 `Ctrl+G` 语义替换**：在 `zsh` / `bash` / `fish` 命令行中直接输入自然语言（例如 `看看哪些后台服务在跑`、`撤回上次提交`、`在访达里打开当前目录`），按 `Ctrl+G` 即可离线替换为最优可执行命令；日常普通输入仍走毫秒级实时快路径
- **Unix 历史精准解析**：支持 `zsh` metafied UTF-8/中文解码 + 扩展时间戳 + `\` 多行续行、`bash` `HISTTIMEFORMAT` 时间戳行、`fish` `when:` 时间戳与转义字符，并遵循 `HISTFILE`、`ZDOTDIR`、`XDG_CONFIG_HOME`、`XDG_DATA_HOME`
- **剪贴板与生态支持**：macOS 使用 `pbcopy`；Linux 自动识别 Wayland（`wl-copy`）、X11（`xclip`/`xsel`）及 WSL2（`clip.exe`）；项目检测额外支持 Rust（`Cargo.toml`）、Make（`Makefile`）与 Bun（`bun.lock`）

默认快捷键：

- `RightArrow`（zsh，含 tmux/iTerm2 应用模式 `^[OC`） / `Alt+RightArrow`：接受整条预测
- `Alt+Shift+RightArrow` / `Alt+f`：按词接受预测
- `Ctrl+G`（zsh / bash / fish）：用本地离线语义将当前输入替换为最优命令

### 一键安装环境变量总览

| 环境变量 | 适用脚本 | 说明 |
| --- | --- | --- |
| `CLIAI_VERSION` | `install.ps1`, `install-unix.sh` | 指定安装版本（如 `v0.3.0`），默认 `latest` |
| `CLIAI_GITHUB_REPOSITORY` | `install.ps1`, `install-unix.sh` | 覆盖下载仓库，默认 `hailuo1122/cliai-semantic` |
| `CLIAI_INSTALL_DIR` / `CLIAI_INSTALL_BIN_DIR` | `install.ps1` / `install-unix.sh` | 自定义二进制安装目录 |
| `CLIAI_SHELL_INTEGRATION` | `install.ps1` | `Predictor`（默认）/ `HelpersOnly` / `None` |
| `CLIAI_ENABLE_ZSH` / `CLIAI_ENABLE_BASH` / `CLIAI_ENABLE_FISH` | `install-unix.sh`, `install.sh` | 设为 `1` 自动启用 zsh / bash / fish 集成 |
| `CLIAI_AUTO_ENABLE_SHELL` | `install-unix.sh` | 设为 `1` 自动识别当前 `$SHELL` 并启用集成 |
| `CLIAI_PACKAGE_MANAGER` | 运行时 | 可选覆盖自动识别的包管理器（`brew`/`apt`/`dnf`/`pacman`/`zypper`/`apk`/`winget`） |
| `CLIAI_SKIP_HISTORY_IMPORT` | 全部 | 设为 `1` 跳过安装后的 `cliai history import` 预热 |
| `CLIAI_SEMANTIC_ENABLED` / `CLIAI_SEMANTIC_REALTIME` | 全部 | 安装后写入 `semantic.enabled` / `semantic.realtime_enabled` |
| `CLIAI_SEMANTIC_THRESHOLD` | 全部 | 安装后写入 `semantic.threshold`（范围 `0.20` ~ `0.95`） |
| `CLIAI_SEMANTIC_MODEL_PATH` / `CLIAI_SEMANTIC_MODEL_SHA256` | 全部 | 安装后写入本地模型路径与 SHA256 校验值 |

### GitHub Release 手动安装

Windows：

- 下载 `cliai_Windows_x86_64.zip` 或 `cliai_Windows_ARM64.zip`
- 解压后执行 `.\cliai.exe shell install powershell`
- 如果只想要 helper，可执行 `.\cliai.exe shell install powershell-helpers`

Linux / macOS：

- 下载对应的 `cliai_Linux_*.tar.gz` 或 `cliai_macOS_*.tar.gz`
- 解压后执行 `./scripts/install-unix.sh`

### 分发状态

- 当前可用：GitHub Release、Windows 安装脚本、Linux apt 包 `cliai`
- 待公开分发：winget `Sanqiu.Cliai`、Chocolatey `sanqiu-cliai`
- 未提供现成 Homebrew tap：如需 `brew install` 仍需单独维护 tap

## 命令总览

```text
cliai predict <query>
cliai predictor serve
cliai history import
cliai config show
cliai config set <key> <value>
cliai feedback show
cliai feedback accept --query <query> <command>
cliai shell init <powershell|bash|zsh>
cliai shell install <powershell|bash|zsh>
cliai shell init powershell-helpers
cliai shell install powershell-helpers
cliai selftest
cliai version
```

## `predict` 命令

用法：

```powershell
cliai predict [flags] <query>
```

支持参数：

- `--limit <N>`：限制返回候选数，默认 `5`
- `--shell <name>`：指定 shell
- `--json`：输出 JSON
- `--cwd <path>`：指定工作目录，用于项目上下文检测
- `--debug`：输出调试信息到标准错误
- `--copy`：复制最佳命令或交互选中的命令
- `--command-only`：只输出最优命令（走实时快路径，默认不触发语义层）
- `--interactive`：进入交互式选择模式（默认开启本地语义理解）
- `--realtime`：强制走实时快路径（除非 `semantic.realtime_enabled=true`，否则不加载语义引擎）
- `--no-semantic`：本次调用禁用本地语义层

示例：

```powershell
cliai predict "git st"
cliai predict --limit 3 "安装 vscode"
cliai predict --json "搜索 docker"
cliai predict --cwd D:\code\myapp "启动"
cliai predict --debug "进入 src"
cliai predict --command-only "run tests"
cliai predict --interactive --copy "进入 src"
```

默认输出列：

- `COMMAND`
- `SOURCE`
- `RISK`
- `WHY`

风险级别：

- `safe`：低风险建议
- `caution`：安装、升级、切换分支、启动服务等
- `danger`：删除、关机、格式化等高风险命令

JSON 示例：

```json
[
  {
    "command": "winget install vscode",
    "reason": "install package from natural-language intent",
    "source": "template",
    "score": 128,
    "risk": "caution"
  }
]
```

`source` 常见取值：

- `template`
- `builtin`
- `context`
- `semantic`
- `powershell-history` / `powershell-history+semantic`

## 本地语义理解与离线模型

`cliai` 内置了完全离线、零外部依赖（`CGO_ENABLED=0`）的轻量本地语义层，遵循以下原则：

1. **规则优先（Rule-First）**：当规则模板或精确前缀（如 `git st`）高置信命中时，直接返回规则结果，不触发语义计算，也不加载模型。
2. **仅做检索与重排，绝不编造命令**：语义层只对现有内置命令库、模板和本地历史命令做余弦相似度匹配与融合排序；低于阈值（默认 `0.55`）时宁可不猜。
3. **快慢路径分离与懒加载**：`version`、`selftest`、shell 启动以及实时补全快路径默认不加载语义引擎；显式 `cliai predict` / `--interactive` 首次需要时才懒加载并持久化增量向量缓存（`semantic_cache.json`）。
4. **严格规则风控**：`safe` / `caution` / `danger` 完全由规则层 `riskLevel` 判定，即使口语化表达命中历史中的高危命令（如“把这个目录全删了”、“格式化这块盘”），也绝不会降级或伪装其 `danger` 标记。

### 配置开关与环境变量

```powershell
cliai config set semantic.enabled true
cliai config set semantic.realtime_enabled false
cliai config set semantic.threshold 0.55
cliai config set semantic.model_path D:\models\bge-small-zh-v1.5
cliai config set semantic.model_sha256 <64-char-sha256-hex>
```

支持的配置项与对应环境变量：

| 配置项 | 默认值 | 环境变量 | 说明 |
| --- | --- | --- | --- |
| `semantic.enabled` | `true` | `CLIAI_SEMANTIC_ENABLED` | 显式 `predict` / `--interactive` 是否启用本地语义层 |
| `semantic.realtime_enabled` | `false` | `CLIAI_SEMANTIC_REALTIME` | 实时补全（`predictor serve` / `--command-only` / `--realtime`）是否启用语义 |
| `semantic.threshold` | `0.55` | `CLIAI_SEMANTIC_THRESHOLD` | 余弦相似度阈值，范围 `[0.20, 0.95]` |
| `semantic.model_path` | `""` | `CLIAI_SEMANTIC_MODEL_PATH` | 可选本地模型路径（目录、`model_quantized.onnx` 或 `static_model.json`）；留空使用内置零依赖离线语义编码器 |
| `semantic.model_sha256` | `""` | `CLIAI_SEMANTIC_MODEL_SHA256` | 可选模型文件 SHA256 校验值；配置后若校验不通过将拒绝加载 |

### 可选本地 ONNX 模型离线部署与 SHA256 校验

默认情况下无需下载任何外部模型即可完全离线使用。如果你希望使用更强的中英双语神经向量模型（推荐 `Xenova/bge-small-zh-v1.5` INT8 量化版，约 24 MB，MIT 协议）：

1. 在有网环境手动下载 `model_quantized.onnx` 与 `vocab.txt` 到本地目录（例如 `%APPDATA%\cliai\models\bge-small-zh-v1.5` 或 `~/.config/cliai/models/bge-small-zh-v1.5`）；`cliai` 运行期绝不会自动联网下载。
2. 计算并固定 SHA256 校验值：
   - Windows PowerShell：`Get-FileHash .\model_quantized.onnx -Algorithm SHA256`
   - Linux / macOS：`sha256sum model_quantized.onnx`
3. 写入配置：
   ```powershell
   cliai config set semantic.model_path "C:\Users\YOU\AppData\Roaming\cliai\models\bge-small-zh-v1.5"
   cliai config set semantic.model_sha256 "<上面算出的64位十六进制SHA256>"
   ```
4. Windows 零 CGO ONNX Runtime 加载：将 `onnxruntime.dll` 放到 `cliai.exe` 同目录，或设置 `CLIAI_ONNXRUNTIME_PATH` 指向该 DLL；未提供时自动平滑回退到内置离线语义编码器，并在 `--debug` 中显示 `semantic_note`。

### 实测性能与资源开销（Windows x86_64, `CGO_ENABLED=0`）

| 指标 | 实测数据 |
| --- | --- |
| 实时快路径 `predictor serve`（1000 条历史，语义关闭） | P50 `2.29 ms`，P95 `3.94 ms`，常驻 RSS `13.68 MB` |
| 实时 `predictor serve`（开启 `semantic.realtime_enabled=true`，热缓存） | P50 `2.93 ms`，P95 `4.12 ms`，常驻 RSS `14.01 MB`（增量 `+0.33 MB`） |
| 显式 `cliai predict`（热缓存，含进程冷启动与限时 git 元数据） | P50 `224 ms`，P95 `280 ms` |
| 内置语义引擎冷加载耗时（`--debug` `load_ms`） | `~0.52 ms` |
| 二进制体积变化（`cliai.exe`） | `4.71 MB` -> `5.16 MB`（`+0.45 MB`） |
| 16 项中英口语/拼写容错黄金回归集通过率 | 语义开启后 `16/16 (100%)` |

## `feedback` 命令

```powershell
cliai feedback show
cliai feedback show --json
cliai feedback accept --query "安装 vscode" winget install vscode
```

作用：

- 查看反馈记录
- 手动记录某次查询最终接受的命令
- 配合 `predict --interactive` 自动学习

## `history` 命令

```powershell
cliai history import [--file path]
```

默认历史路径：

- Windows PowerShell：`%USERPROFILE%\AppData\Roaming\Microsoft\Windows\PowerShell\PSReadLine\ConsoleHost_history.txt`
- Linux/macOS PowerShell：`~/.local/share/powershell/PSReadLine/ConsoleHost_history.txt`
- bash：`~/.bash_history`
- zsh：`~/.zsh_history`
- fish：`~/.local/share/fish/fish_history`

## `config` 命令

查看配置：

```powershell
cliai config show
```

设置配置：

```powershell
cliai config set shell powershell
cliai config set history_path D:\custom\ConsoleHost_history.txt
cliai config set local.max_history 5000
```

当前支持的配置项：

- `shell`
- `history_path`
- `local.max_history`
- `semantic.enabled`
- `semantic.realtime_enabled`
- `semantic.threshold`
- `semantic.model_path`
- `semantic.model_sha256`

配置示例：

```json
{
  "shell": "powershell",
  "history_path": "C:\\Users\\YOUR_NAME\\AppData\\Roaming\\Microsoft\\Windows\\PowerShell\\PSReadLine\\ConsoleHost_history.txt",
  "local": {
    "max_history": 4000
  },
  "semantic": {
    "enabled": true,
    "realtime_enabled": false,
    "model_path": "",
    "threshold": 0.55
  }
}
```

环境变量：

- `CLIAI_SHELL`
- `CLIAI_HISTORY_PATH`
- `CLIAI_SEMANTIC_ENABLED`
- `CLIAI_SEMANTIC_REALTIME`
- `CLIAI_SEMANTIC_THRESHOLD`
- `CLIAI_SEMANTIC_MODEL_PATH`
- `CLIAI_SEMANTIC_MODEL_SHA256`

## `shell` 命令

用法：

```powershell
cliai shell init powershell
cliai shell install powershell
cliai shell init powershell-helpers
cliai shell install powershell-helpers
cliai shell init zsh
cliai shell install zsh
cliai shell init bash
cliai shell install bash
```

如果你只想安装 `csg` / `csi` / `csc` 这些 PowerShell helper，而不处理完整预测器集成，也可以单独执行：

```powershell
cliai shell install powershell-helpers
```

PowerShell helper 别名：

- `csg`：普通建议
- `csi`：交互式选择并复制
- `csc`：只输出最佳命令

PowerShell 示例：

```powershell
csg "安装 vscode"
csi "git st"
csc "run tests"
```

PowerShell helper 安装与卸载：

```powershell
cliai shell install powershell-helpers
. $PROFILE
```

- helper 只安装 `csg` / `csi` / `csc`，不改动完整预测器模块
- helper 代码会写入 `$PROFILE` 中由 `# >>> cliai helpers >>>` 和 `# <<< cliai helpers <<<` 包裹的区块
- 如需卸载，删除这段标记区块并重新打开 PowerShell

## 实时预测

### PowerShell

`cliai shell install powershell` 会安装 `CliaiPredictor` 并启用实时灰字预测。

前置要求：

- PowerShell `7.2+`
- PSReadLine `2.2.2+`
- `.NET SDK 8` 仅在需要本地编译预测器模块时必需

验证方法：

```powershell
Import-Module CliaiPredictor
(Get-PSSubsystem -Kind CommandPredictor).Implementations |
  Select-Object Id, Name, Description
```

卸载或回滚：

- 删除 `$PROFILE` 中 cliai 写入的 PowerShell 集成区块
- 删除 `~/Documents/PowerShell/Modules/CliaiPredictor/<version>` 目录
- 重新打开 PowerShell，必要时再执行 `Import-Module PSReadLine`

### zsh

`zsh` 提供原生灰字预测，推荐在 Linux、macOS、WSL2 上优先使用：

```bash
cliai shell install zsh
```

### bash

`bash` 提供快捷接受预测：

```bash
cliai shell install bash
```

常用按键：

- `Alt+RightArrow`：接受整条预测
- `Alt+Shift+RightArrow`：接受一个词
- `Alt+f`：更稳定的按词接受后备方案

## 工作原理

预测流程主要分为 5 步：

1. 读取当前工作目录、shell、历史缓存和反馈记录
2. 检测项目类型，如 `go.mod`、`package.json`、`pyproject.toml`、`Dockerfile`、`.git`
3. 从内置规则、自然语言模板、项目上下文和历史命令中召回候选
4. 根据前缀、关键词、频率、近期性和反馈记录做本地排序
5. 输出表格、JSON 或进入交互式选择，并在接受后回写反馈

## 项目结构

```text
cliai/
├─ .github/
├─ docs/
├─ internal/
│  ├─ app/
│  ├─ config/
│  ├─ feedback/
│  ├─ history/
│  ├─ predict/
│  ├─ project/
│  └─ semantic/
├─ packaging/
├─ predictor/
├─ scripts/
├─ CHANGELOG.md
├─ README.md
├─ README_EN.md
├─ go.mod
└─ main.go
```

## 开发与测试

本地运行：

```powershell
go run . version
go run . selftest --json
go run . predict "安装 vscode"
go run . predict --debug "run tests"
```

构建：

```powershell
go build -o cliai.exe .
```

如果你希望直接在仓库根目录验证最新行为，重新构建当前目录二进制：

```powershell
go build -o .\cliai.exe .
```

运行全部测试：

```powershell
go test ./...
```

预测器基准：

```powershell
go test ./internal/predict -run ^$ -bench BenchmarkPredict
```

## 发布

CI 文件：

- `.github/workflows/ci.yml`

Release 文件：

- `.github/workflows/release.yml`

推送 `v*` tag 后，Release 工作流会自动构建：

- Windows zip
- Linux/macOS tar.gz
- Linux `.deb`
- apt 仓库元数据
- SHA256

更多细节见 [RELEASE.md](file:///d:/sanqiu/cliai/docs/RELEASE.md)。

## 常见问题

### 为什么不会直接执行命令

这是刻意设计：

- 工具负责召回、排序、解释和交互选择
- 最终执行权仍然在用户手里

### 为什么历史里有些命令没被学进去

历史导入会过滤：

- 空命令
- 超长命令
- 疑似带敏感字段的命令

例如包含 `Authorization`、`Bearer`、`password`、`api_key`、`token` 的内容会被跳过。

### 为什么中文有时会乱码

通常是终端编码问题。Windows 下可尝试：

```powershell
chcp 65001
```

### `Set-PSReadLineOption -PredictionSource` 报错怎么办

如果安装 PowerShell 预测器时看到 `PredictionSource` 参数不支持、取值无效，通常是 PowerShell 或 PSReadLine 版本偏旧。

可按下面顺序排查：

```powershell
$PSVersionTable.PSVersion
Get-Module PSReadLine -ListAvailable | Select-Object Name, Version, Path
```

- 推荐使用 PowerShell `7.2+`
- 推荐使用 PSReadLine `2.2.2+`
- 如果只想先恢复 helper 工作流，可执行 `cliai shell install powershell-helpers`
- 升级 PowerShell / PSReadLine 后，重新执行 `cliai shell install powershell`

如果你是源码用户，也可以先重新构建最新可执行文件再安装：

```powershell
go build -o .\cliai.exe .
.\cliai.exe shell install powershell
```

## 许可证

本项目采用 [MIT License](./LICENSE)。
