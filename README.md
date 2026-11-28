# cliai

> **一个嘴上说着“我绝不碰你的文件、不连云端、不吃 API Key”，但当你对着黑框框敲出“把刚改的提交了”“查一下占用 8080 端口的进程”甚至手滑敲成 `git staus` 时，能瞬间秒懂你心思的本地离线终端嘴替。**

[![Release](https://img.shields.io/github/v/release/hailuo1122/cliai-semantic?style=flat-square)](https://github.com/hailuo1122/cliai-semantic/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/hailuo1122/cliai-semantic/ci.yml?branch=main&style=flat-square)](https://github.com/hailuo1122/cliai-semantic/actions)
[![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS-blue?style=flat-square)](#全平台支持一览)
[![Zero Cloud](https://img.shields.io/badge/Cloud%20LLM-0%20Tokens-brightgreen?style=flat-square)](#它为什么这么硬核又克制)

- 项目仓库：[hailuo1122/cliai-semantic](https://github.com/hailuo1122/cliai-semantic)
- 致敬上游：[xjwm5685-ui/cliai](https://github.com/xjwm5685-ui/cliai)
- 摸鱼与交流圣地：[Linux.do](https://linux.do)
- 英文版 README：[README_EN.md](./README_EN.md)
- 更新日志：[CHANGELOG.md](./CHANGELOG.md)

---

## 为什么你需要它？（灵魂拷问环节）

当代程序员在终端里的日常三大哲学难题：

1. **“我昨天明明敲过那条超好用的 `lsof` / `ss` / `Get-NetTCPConnection` 命令，今天怎么死活想不起来？”**
2. **“我只是想撤回上次 commit，顺便看看 8080 端口是谁占着茅坑不拉屎，至于打开浏览器问 AI、等它吐 500 字小作文、再消耗我的 Token 额度吗？”**
3. **“我都敲到 `doker ps` 和 `git staus` 了，终端你能不能别冷冰冰地回我一句 `command not found`，稍微懂点人情世故？”**

`cliai` 的出现，就是为了治好这些终端失忆症、手癌拼写症和“切平台忘命令综合征”。

它不是那种“自作主张帮你敲回车把生产库删了”的莽夫执行器，而是**一个克制、高速、完全离线、懂你项目上下文的命令建议器**：

- **零云端、零 API Key、零联网请求**：断网、飞机上、公司内网、保密机房照常丝滑起飞；不读你的源码内容，不上传任何历史记录。
- **快慢双轨，绝不卡手**：平时敲命令实时灰字补全走毫秒级规则快路径；显式提问或按 `Ctrl+G` 时，纯 Go 本地离线双语语义引擎才按需上场。
- **三端原生，拒绝“把 Linux 全当 Ubuntu”**：Windows 用 `winget`/`PowerShell`，macOS 懂 `brew`/`open`/`vm_stat`/`launchctl`，Linux 自动识别 `apt`/`dnf`/`pacman`/`zypper`/`apk` 与 `systemctl`/`journalctl`/`ss`。
- **只出主意，不替你背锅**：高危命令（比如“把这个目录全删了”“格式化这块盘”“`dd if=`”“`diskutil eraseDisk`”）会被规则引擎当场贴上鲜红的 `danger` 警告标签，绝不伪装成无害补全骗你按回车。

---

## 一眼看懂它有多懂你

在终端里直接说人话（或者手抖拼错）：

```bash
cliai predict "把刚改的提交了"          # -> git add -A && git commit -m "update"
cliai predict "撤回上次提交"            # -> git reset --soft HEAD~1
cliai predict "查一下占用8080端口的进程" # Windows -> Get-NetTCPConnection | Linux -> ss -tulpn | macOS -> lsof -i :8080
cliai predict "跑一下单测"              # Go -> go test ./... | Rust -> cargo test | Node -> pnpm/npm test
cliai predict "安装 ripgrep"            # macOS -> brew install | Arch -> pacman -S | Fedora -> dnf install | Debian -> sudo apt install
cliai predict "看看后台服务状态"        # Linux -> systemctl ... | macOS -> brew services list / launchctl list
cliai predict "git staus"              # -> git status （治好手癌）
cliai predict "doker ps"               # -> docker ps  （顺手抢救）
cliai predict "把这个目录全删了"        # -> 给出对应删除命令，同时明确标红 RISK=danger，劝你三思
```

想更爽？在 **`zsh` / `bash` / `fish`** 里直接敲一句人话，按一下 **`Ctrl+G`**，光标前的自然语言当场就地变身成对应平台的原生命令（不自动回车，确认没毛病再敲）：

```text
$ 查一下占用8080端口的进程  <按 Ctrl+G>
$ ss -tulpn                 # Linux 现场变身
$ lsof -i :8080             # macOS 现场变身
```

---

## 一键安装（30 秒上车，别磨叽）

### Windows（PowerShell 一键全家桶）

```powershell
iwr -useb https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install.ps1 | iex
```

这行命令会自动帮你干完所有脏活累活：
1. 自动识别 `amd64` / `arm64`，从最新 GitHub Release 下载二进制并校验 SHA256
2. 安装到 `%LOCALAPPDATA%\Programs\cliai` 并写入用户 `PATH`
3. 自动导入本地 PowerShell 历史并预热离线语义缓存（`semantic_cache.json`）
4. 安装 `CliaiPredictor` 原生实时灰字预测模块 + `csg` / `csi` / `csc` 快捷命令

装完**重开一个终端**，敲一句 `cliai selftest` 看看绿灯就完事了。

> **嫌全家桶太重？支持点菜式安装：**
> ```powershell
> # 只要 csg / csi / csc 快捷函数，不要灰字预测器：
> $env:CLIAI_SHELL_INTEGRATION = "HelpersOnly"
> iwr -useb https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install.ps1 | iex
>
> # 只要纯二进制，啥配置都别动：
> $env:CLIAI_SHELL_INTEGRATION = "None"
> $env:CLIAI_SKIP_HISTORY_IMPORT = "1"
> iwr -useb https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install.ps1 | iex
> ```

---

### Linux / macOS（一条 `curl` 直接起飞）

只装二进制并预热语义缓存（装到 `~/.local/bin/cliai`）：

```bash
curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | bash
```

**推荐：按你的 Shell 顺手把集成和 `Ctrl+G` 一起开了：**

```bash
# 自动识别你当前的 $SHELL（zsh / bash / fish）并一把梭配置好：
curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | \
  env CLIAI_AUTO_ENABLE_SHELL=1 bash
```

也可以精确指定 Shell：

```bash
# zsh（含实时灰字补全 + Ctrl+G 行内语义替换）
curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | \
  env CLIAI_ENABLE_ZSH=1 bash && exec zsh

# bash（含 Alt+Right 补全 + Ctrl+G 行内语义替换，macOS 自动识别 ~/.bash_profile）
curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | \
  env CLIAI_ENABLE_BASH=1 bash

# fish（写入 ~/.config/fish/conf.d/cliai.fish + Ctrl+G 行内语义替换）
curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install-unix.sh | \
  env CLIAI_ENABLE_FISH=1 bash
```

### Debian / Ubuntu 党专属（APT 源安装）

```bash
curl -fsSL https://raw.githubusercontent.com/hailuo1122/cliai-semantic/main/install.sh | \
  env CLIAI_INSTALL_PACKAGE=1 CLIAI_AUTO_ENABLE_SHELL=1 bash
```

### 从源码编译（纯 Go 零 CGO，强迫症最爱）

```bash
git clone https://github.com/hailuo1122/cliai-semantic.git
cd cliai-semantic
CGO_ENABLED=0 go build -o cliai .
./cliai history import
./cliai selftest
```

---

## 全平台支持一览

| 能力 | Windows | Linux | macOS |
| --- | --- | --- | --- |
| 纯离线二进制（`CGO_ENABLED=0`） | `amd64` / `arm64` | `amd64` / `arm64` / `.deb` | `amd64` / `arm64`（Apple Silicon 原生） |
| 自动识别包管理器 | `winget` | `apt` / `dnf` / `pacman` / `zypper` / `apk` / `brew` | `brew` |
| 系统原生命令与语义 | `Get-NetTCPConnection` / `Get-PSDrive` / `explorer .` | `systemctl` / `journalctl` / `ss` / `free -h` / `ip` / `xdg-open .` | `open .` / `vm_stat` / `top -l 1` / `launchctl` / `brew services` / `ifconfig` |
| Shell 深度集成 | PowerShell 7 原生灰字预测 + 5.1 Helpers | `zsh` 灰字 / `bash` / `fish` + `Ctrl+G` 语义替换 | `zsh` 灰字 / `bash` / `fish` + `Ctrl+G` 语义替换 |
| 历史记录解析 | PSReadLine 历史 | `zsh`（含 0x83 metafied 中文/时间戳/多行）/ `bash` / `fish` | `zsh` / `bash` / `fish`（遵循 `$SHELL`/`ZDOTDIR`/`HISTFILE`） |
| 交互复制剪贴板 | `clip` | Wayland `wl-copy` / X11 `xclip`/`xsel` / WSL2 `clip.exe` | `pbcopy` |

---

## 日常怎么玩最顺手？

### 1. 四大快捷方式（装完 Shell 集成自带）

| 命令 / 快捷键 | 干嘛用的 | 适用场景 |
| --- | --- | --- |
| **`csg "你的需求"`** | 列出 Top 5 候选命令 + 来源 + 风险等级 + 解释 | 忘了命令怎么写，想挑一个最稳的 |
| **`csi "你的需求"`** | 交互式上下/数字选择，选完直接进剪贴板并记住你的偏好 | 选完 `Ctrl+V` / `Cmd+V` 粘出来就跑 |
| **`csc "你的需求"`** | 直接吐出最稳的那 1 条命令（自动走离线语义） | 适合配合管道、脚本或者懒得看表格 |
| **`Ctrl+G`**（`zsh`/`bash`/`fish`） | 把当前命令行里敲的自然语言**原地替换**为最佳命令 | 终端里最爽的“说人话变命令”绝招 |

> **实时灰字补全快捷键：**
> - **PowerShell 7**：`Alt+Right` 接受整条，`Alt+Shift+Right` 按词接受
> - **`zsh`**：`RightArrow`（兼容普通模式与 tmux/iTerm2 应用模式）或 `Alt+Right` 接受整条，`Alt+f` 按词接受
> - **`bash`**：`Alt+Right` 接受整条，`Alt+f` 按词接受

### 2. 项目上下文“读心术”

`cliai` 会自动向上探测你的项目根目录标记（绝不读你的代码内容，只看特征文件名和轻量 Git 状态），同一个“跑测试”或“启动”在不同目录里会自动切换画风：

- **Go**（`go.mod`） -> `go test ./...` / `go build ./...`
- **Rust**（`Cargo.toml`） -> `cargo test` / `cargo run` / `cargo check`
- **Node / Bun**（`package.json` / `pnpm-lock.yaml` / `bun.lock`） -> 自动匹配 `bun` / `pnpm` / `yarn` / `npm`
- **Python**（`pyproject.toml` / `requirements.txt`） -> `pytest` / `python3 -m venv .venv`
- **Makefile**（`Makefile`） -> `make` / `make test`
- **Docker & Git** -> 感知工作区脏状态与未跟踪文件，帮你优先排好 `git diff` / `git commit` / `git clean -fdn`

### 3. 越用越懂你的“记仇与记恩”机制

- 每次通过 `cliai predict --interactive`（或 `csi`）挑中一条命令，`cliai` 会默默记一笔正反馈，下次类似场景优先把它抬上榜首。
- 历史导入自带“洁癖过滤器”：自动剔除超长废话、粘贴错的终端输出、裸 URL，以及包含 `Authorization` / `Bearer` / `password` / `api_key` / `token` 等疑似敏感凭据的命令，绝不把你的密钥学进缓存。

---

## 常用 CLI 命令速查

```bash
cliai predict "把刚改的提交了"              # 常规预测（默认开启离线语义）
cliai predict --interactive "查端口"        # 交互式选择并复制到剪贴板
cliai predict --semantic --command-only "看内存" # 强制启用语义且只输出单条命令
cliai predict --no-semantic "git st"       # 纯规则快路径（跳过语义层）
cliai predict --debug "看看改了啥"          # 看透打分明细（rule / semantic / similarity / feedback）

cliai history import                       # 按当前 Shell 导入历史并更新向量缓存
cliai history import --shell zsh           # 显式指定导入某个 Shell 的历史

cliai shell install powershell             # 安装 PowerShell 完整预测器 + Helpers
cliai shell install zsh                    # 写入 zsh 集成（支持 ZDOTDIR）
cliai shell install bash                   # 写入 bash 集成（macOS 自动适配 ~/.bash_profile）
cliai shell install fish                   # 写入 ~/.config/fish/conf.d/cliai.fish

cliai config show                          # 查看当前所有配置
cliai config set semantic.threshold 0.55   # 调整语义置信阈值（太保守调低，太激进调高）
cliai selftest                             # 一键体检（看版本/OS/Shell/包管理器/剪贴板/缓存状态）
cliai selftest --json                      # 机器可读版体检报告
```

---

## 进阶玩法与环境变量

| 配置项 | 环境变量 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `semantic.enabled` | `CLIAI_SEMANTIC_ENABLED` | `true` | 开启/关闭本地离线语义层 |
| `semantic.realtime_enabled` | `CLIAI_SEMANTIC_REALTIME` | `false` | 是否在每次按键的实时预测中也启用语义（默认关闭以保持毫秒级手感） |
| `semantic.threshold` | `CLIAI_SEMANTIC_THRESHOLD` | `0.55` | 语义最低相似度阈值，低于阈值宁缺毋滥、绝不瞎猜 |
| `semantic.model_path` | `CLIAI_SEMANTIC_MODEL_PATH` | 空 | 可选：加载自定义本地离线静态词向量 JSON 或 ONNX 模型（无需 CGO） |
| `semantic.model_sha256` | `CLIAI_SEMANTIC_MODEL_SHA256` | 空 | 可选：本地模型的 SHA256 校验值，防篡改 |
| — | `CLIAI_PACKAGE_MANAGER` | 自动检测 | 强行指定包管理器（`brew`/`apt`/`dnf`/`pacman`/`zypper`/`apk`/`winget`） |

---

## 它为什么这么硬核又克制？

1. **三不原则**：不发网络请求、不读源码文件、不凭空捏造命令（语义层只负责对本地候选池做召回与重排，绝不会幻觉出莫名其妙的参数）。
2. **风险分级完全不交给“玄学”**：`safe` / `caution` / `danger` 标签 100% 由确定性规则判定，不管语义模型多自信，危险命令永远不会洗白成 `safe`。
3. **懒加载 + 增量磁盘缓存**：实时路径不触发模型加载；候选向量增量落盘在本地 `semantic_cache.json`，冷启动和热查询都轻得像一阵风。

---

## 本地开发与测试

```bash
gofmt -w .
go vet ./...
go test -count=1 ./...
go test ./internal/predict -run ^$ -bench BenchmarkPredict
```

目录结构一目了然：

```text
cliai/
├─ internal/
│  ├─ app/        # CLI 入口、各 Shell 集成片段、剪贴板、体检 selftest
│  ├─ config/     # 跨平台配置与环境变量解析（支持 XDG / ZDOTDIR / HISTFILE）
│  ├─ feedback/   # 本地采纳反馈记录
│  ├─ history/    # PSReadLine / zsh (metafied) / bash / fish 历史解析与脱敏过滤
│  ├─ predict/    # 核心打分引擎、意图模板、多发行版包管理器、风险规则与语义融合
│  ├─ project/    # Go / Rust / Node / Bun / Python / Make / Docker / Git 项目上下文探测
│  └─ semantic/   # 纯 Go 离线双语语义编码器、拼写纠错、本地模型加载与增量向量缓存
├─ predictor/     # PowerShell 7 ICommandPredictor (.NET) 桥接模块
├─ scripts/       # 跨平台安装、打包、APT 仓库与 Homebrew 公式生成脚本
└─ .github/       # 三平台 CI 与自动 Release 流水线
```

---

## 常见问题（防踩坑指南）

- **Q：为什么选完命令不直接帮我回车执行？**
  A：因为终端里少敲一次确认，可能多写一篇事故复盘。`cliai` 负责把最靠谱的命令递到你手边，最后的回车键永远归你掌管。
- **Q：我在 Linux 换了好几个发行版，它会傻傻地给我推 `apt` 吗？**
  A：不会。它会按当前系统自动切换 `pacman` / `dnf` / `zypper` / `apk` / `apt` / `brew`，你也可以用 `CLIAI_PACKAGE_MANAGER=pacman` 随时指定。
- **Q：Windows 终端中文乱码怎么办？**
  A：敲一下 `chcp 65001` 切到 UTF-8，或者换用 Windows Terminal + PowerShell 7，世界立刻清净。
- **Q：怎么彻底卸载？**
  A：删掉二进制（Windows 在 `%LOCALAPPDATA%\Programs\cliai`，Unix 在 `~/.local/bin/cliai`）、删掉配置缓存目录（`%APPDATA%\cliai` 或 `~/.config/cliai`），再把你 shell 配置文件里 `# >>> cliai ... >>>` 到 `# <<< cliai ... <<<` 之间的块删掉即可，干干净净不留牛皮癣。

---

如果这个小工具帮你省下了哪怕三次切出去查命令的时间，欢迎点个 Star，或者去 [Issues](https://github.com/hailuo1122/cliai-semantic/issues) 提提奇奇怪怪的自然语言用例，让我们把它调教得更懂打工人！
