# 发布与推广清单

仓库表面的信息比代码更影响 star 转化率。这份清单按“投入产出比”排序，前四项基本是一次性工作。

## 1. 仓库设置（10 分钟，立刻做）

**Description**（GitHub 搜索会索引这段）：

```
Offline bilingual (zh/en) terminal command suggestor — zero cloud, zero API key, 2.7 MB single binary, Windows/Linux/macOS.
```

**Topics**（当前为空，等于放弃了 GitHub 的 topic 页流量）：

```
cli  terminal  shell  zsh  bash  fish  powershell  windows  macos  linux
command-line  productivity  offline  no-llm  semantic-search  go  developer-tools
```

**Social preview**：上传 1280×640 图片。终端截图 + 一行大字“说人话，出命令”，右下角放 `github.com/hailuo1122/cliai-semantic`。

**其他开关**：开启 Discussions（“这句话它没懂”类讨论比 issue 更轻）、给 issue 模板加 `good first issue` 标签、把 `docs/demo.gif` 挂到 README 顶部。

## 2. 演示 GIF 分镜（15 秒，决定 50% 的转化）

录制环境：Windows Terminal + PowerShell 7，字号调到 16 以上，背景深色。

| 时间 | 画面 | 字幕 |
| --- | --- | --- |
| 0–2s | 空提示符，缓慢敲 `git staus` | 手滑是常态 |
| 2–4s | 灰色补全出现 `git status`，按 `Alt+Right` 接受 | 不用等云端 |
| 4–8s | 敲 `把这堆容器全停了`，按 `Ctrl+G`，整行变成 `docker stop $(docker ps -q)` | 说人话，原地变命令 |
| 8–11s | 敲 `压缩一下这个文件夹` → `tar -czvf archive.tar.gz .` | 方向绝不会反 |
| 11–13s | 断网图标亮起，再敲 `查一下占用8080端口的进程`，仍出 `Get-NetTCPConnection` | 断网照样用 |
| 13–15s | 定格项目地址 + “2.7 MB / 0 依赖 / 0 Token” | — |

导出建议：`asciinema` 录制再转 GIF（体积小、字清晰），或用 ScreenToGif 控制在 3 MB 以内。

## 3. 分发渠道（集中在 48 小时内发，才有机会进 Trending）

按顺序，每个渠道换一套开场，别贴同一段文案：

1. **Linux.do**（你本来就在）— 分享创造区，标题带“离线/不要 API Key”，正文放 GIF + 实测数字。
2. **V2EX** — 分享创造节点，重点讲 Windows/PowerShell 这块没人做。
3. **掘金 / 少数派** — 少数派吃“隐私 + 离线”的叙事，标题往“不上传历史”上靠。
4. **HelloGitHub 投稿** — 月刊收录一次能带来几百 star，投稿入口在 hellogithub.com。
5. **Reddit** — r/commandline（主战场）、r/PowerShell、r/golang。英文标题：`cliai: offline command suggestor that turns Chinese/English sentences into shell commands, 2.7 MB, no API key`。
6. **Show HN** — 周二到周四上午（美东）发，标题 `Show HN: Offline CLI command suggestor in 2.7 MB, no API key`。准备好回答“和 atuin/thefuck 有什么区别”。

## 4. 发布前必须核对的

- [ ] `go test ./...` 全绿（README 示例测试在 `internal/predict/readme_examples_test.go`）
- [ ] `go install github.com/hailuo1122/cliai-semantic@latest` 能装（module path 必须与仓库路径一致）
- [ ] Release 产物含 Windows/macOS/Linux 各架构 + `.deb` + SHA256
- [ ] README 顶部有 GIF，首屏三行内说清“是什么/要什么/怎么装”
- [ ] Topics、Description、Social preview 已填
- [ ] 安装脚本 pin 到 tag 的说明已写在 README（`main` 分支管道执行有供应链风险）

## 5. 观测

给所有外链加 UTM（`?utm_source=linuxdo&utm_medium=post`），一周后看 GitHub Traffic → Referring sites，把资源集中到前两名渠道，其余降低频率。

## 6. 已知的下一步（按优先级）

1. **POSIX 实时补全常驻进程**：`zsh`/`bash`/`fish` 目前每次按键 fork 一个进程，靠 history stamp 把 20k 历史从 133 ms 降到 23 ms。下一步应复用已有的 `cliai predictor serve`，用 coproc 常驻，把单键成本压到 2 ms 以内。
2. **ONNX 后端**：现在只有 Windows 能挂真模型，且用硬编码 vtable 调 `onnxruntime.dll`，版本一变就可能崩。建议锁版本 + 在文档标注，长期换官方 binding。
3. **语义缓存格式**：JSON + float 数组，可换二进制把 36 KB 降到 10 KB 以内（当前不是瓶颈，优先级低）。
