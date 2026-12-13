package predict

import (
	"runtime"
	"strings"
)

type CommandSpec struct {
	Command      string
	Description  string
	Keywords     []string
	ProjectTypes []string
	// Platforms restricts a builtin to specific GOOS values (e.g., "linux", "darwin", "windows").
	// Empty means cross-platform (subject to shell compatibility).
	Platforms []string
}

func Builtins() []CommandSpec {
	return builtinsForPlatform(runtime.GOOS, activePackageManager())
}

func builtinsForPlatform(goos string, pm PackageManager) []CommandSpec {
	base := packageManagerBuiltinsFor(pm)
	base = append(base,
		CommandSpec{Command: "Get-ChildItem", Description: "List files in the current directory", Keywords: []string{"ls", "dir", "list", "文件", "目录", "查看"}},
		CommandSpec{Command: "Get-ChildItem -Recurse", Description: "List files recursively", Keywords: []string{"search file", "递归", "遍历"}},
		CommandSpec{Command: "Set-Location", Description: "Change directory", Keywords: []string{"cd", "folder", "directory", "进入", "切换目录"}},
		CommandSpec{Command: "Get-Content", Description: "Read a file", Keywords: []string{"cat", "read", "open file", "读取文件"}},
		CommandSpec{Command: "Select-String", Description: "Search inside files", Keywords: []string{"grep", "find text", "文本搜索", "查内容"}},
		CommandSpec{Command: "ls -la", Description: "List files in the current directory", Keywords: []string{"ls", "list", "files", "目录", "查看"}},
		CommandSpec{Command: "cd", Description: "Change directory", Keywords: []string{"cd", "folder", "directory", "进入", "切换目录"}},
		CommandSpec{Command: "cat", Description: "Read a file", Keywords: []string{"cat", "read", "open file", "读取文件"}},
		CommandSpec{Command: "grep -R", Description: "Search inside files recursively", Keywords: []string{"grep", "find text", "search file", "文本搜索", "查内容"}},
		CommandSpec{Command: "git status", Description: "Show git working tree status", Keywords: []string{"git", "status", "仓库状态", "工作区", "改动状态"}, ProjectTypes: []string{"git"}},
		CommandSpec{Command: "git diff", Description: "Show unstaged git changes", Keywords: []string{"git", "diff", "改动", "改了啥", "变更", "差异", "what changed", "show changes"}, ProjectTypes: []string{"git"}},
		CommandSpec{Command: "git add -A && git commit -m \"update\"", Description: "Stage and commit current git changes", Keywords: []string{"git", "commit", "stage", "提交", "提交改动", "刚改的提交", "save changes"}, ProjectTypes: []string{"git"}},
		CommandSpec{Command: "git reset --soft HEAD~1", Description: "Undo last commit while keeping changes staged", Keywords: []string{"git", "reset", "undo", "revert", "撤回", "撤销", "回滚", "上次提交", "last commit"}, ProjectTypes: []string{"git"}},
		CommandSpec{Command: "git revert HEAD", Description: "Create a new commit reverting the last commit", Keywords: []string{"git", "revert", "undo", "回滚提交", "撤回提交", "revert last commit"}, ProjectTypes: []string{"git"}},
		CommandSpec{Command: "git clean -fdn", Description: "Preview untracked files that would be removed (dry-run)", Keywords: []string{"git", "clean", "untracked", "未跟踪", "临时文件", "清理未跟踪", "dry-run"}, ProjectTypes: []string{"git"}},
		CommandSpec{Command: "git stash", Description: "Temporarily stash local modifications", Keywords: []string{"git", "stash", "暂存修改", "临时保存"}, ProjectTypes: []string{"git"}},
		CommandSpec{Command: "git pull", Description: "Pull latest changes from remote", Keywords: []string{"git", "pull", "更新代码", "拉取", "拉下来", "远程最新代码", "pull latest"}, ProjectTypes: []string{"git"}},
		CommandSpec{Command: "git push", Description: "Push local commits to remote", Keywords: []string{"git", "push", "推送", "上传代码"}, ProjectTypes: []string{"git"}},
		CommandSpec{Command: "git checkout -b", Description: "Create and switch to a branch", Keywords: []string{"branch", "new branch", "新分支", "切到新分支"}, ProjectTypes: []string{"git"}},
		CommandSpec{Command: "git log --oneline -n 10", Description: "Show a concise git log", Keywords: []string{"history", "commit", "提交记录", "提交历史"}, ProjectTypes: []string{"git"}},
		CommandSpec{Command: "Get-NetTCPConnection -State Listen", Description: "Inspect listening TCP ports and owning process IDs", Keywords: []string{"port", "端口", "占用", "监听", "listening", "进程", "pid"}},
		CommandSpec{Command: "lsof -i -P -n | grep LISTEN", Description: "Inspect listening TCP ports and owning processes", Keywords: []string{"port", "端口", "占用", "监听", "listening", "进程", "pid"}},
		CommandSpec{Command: "ss -tulpn", Description: "Inspect listening TCP/UDP sockets and owning processes on Linux", Keywords: []string{"port", "socket", "端口", "占用", "监听", "listening", "ss", "netstat"}, Platforms: []string{"linux"}},
		CommandSpec{Command: "Get-PSDrive -PSProvider FileSystem", Description: "Show disk usage and free space on drives", Keywords: []string{"disk", "storage", "space", "磁盘", "硬盘", "空间", "还剩多少", "disk usage", "free space", "剩多少空间"}},
		CommandSpec{Command: "df -h", Description: "Show filesystem disk space usage", Keywords: []string{"disk", "storage", "space", "磁盘", "硬盘", "空间", "还剩多少", "disk usage", "free space"}},
		CommandSpec{Command: "free -h", Description: "Show system memory usage on Linux", Keywords: []string{"memory", "ram", "内存", "剩余内存", "还剩多少"}, Platforms: []string{"linux"}},
		CommandSpec{Command: "free -h; df -h", Description: "Show Linux memory and disk usage together", Keywords: []string{"磁盘和内存", "内存和磁盘", "内存 磁盘", "disk and memory"}, Platforms: []string{"linux"}},
		CommandSpec{Command: "vm_stat", Description: "Show macOS virtual memory statistics", Keywords: []string{"memory", "ram", "内存", "剩余内存", "内存占用", "vm_stat"}, Platforms: []string{"darwin"}},
		CommandSpec{Command: "top -l 1 | head -n 10", Description: "Show macOS CPU and memory summary snapshot", Keywords: []string{"memory", "cpu", "ram", "top", "内存", "系统负载", "性能"}, Platforms: []string{"darwin"}},
		CommandSpec{Command: "Get-CimInstance Win32_OperatingSystem | Select-Object FreePhysicalMemory,TotalVisibleMemorySize", Description: "Show Windows memory usage and remaining RAM", Keywords: []string{"memory", "ram", "内存", "剩余内存", "还剩多少"}},
		CommandSpec{Command: "Get-PSDrive -PSProvider FileSystem; Get-CimInstance Win32_OperatingSystem | Select-Object FreePhysicalMemory,TotalVisibleMemorySize", Description: "Show Windows disk and memory usage together", Keywords: []string{"磁盘和内存", "内存和磁盘", "内存 磁盘", "disk and memory"}, Platforms: []string{"windows"}},
		CommandSpec{Command: "Get-ChildItem -File -Recurse | Sort-Object Length -Descending | Select-Object -First 20 FullName,Length", Description: "Find largest files in the current directory", Keywords: []string{"large files", "big files", "大文件", "按大小", "file size", "largest"}},
		CommandSpec{Command: "du -sh * | sort -hr | head -n 20", Description: "Find largest files and folders in the current directory", Keywords: []string{"large files", "big files", "大文件", "按大小", "file size", "disk usage", "largest", "占地方", "占空间", "哪个文件夹最大"}},
		CommandSpec{Command: "ps aux | head -n 20", Description: "List running processes with CPU and memory usage", Keywords: []string{"process", "ps", "进程列表", "运行中进程", "看进程", "查进程", "cpu", "pid"}},
		CommandSpec{Command: "systemctl list-units --type=service --state=running", Description: "List active systemd services on Linux", Keywords: []string{"systemd", "systemctl", "service", "services", "daemon", "后台服务", "系统服务", "服务状态"}, Platforms: []string{"linux"}},
		CommandSpec{Command: "Get-Service | Where-Object { $_.Status -eq 'Running' }", Description: "List running Windows services", Keywords: []string{"service", "services", "daemon", "后台服务", "系统服务", "服务状态", "有哪些服务"}, Platforms: []string{"windows"}},
		CommandSpec{Command: "journalctl -xe --no-pager -n 50", Description: "Inspect recent systemd service logs on Linux", Keywords: []string{"journalctl", "systemd", "logs", "service logs", "系统日志", "服务日志", "看日志", "查日志", "报错", "起不来", "启动失败"}, Platforms: []string{"linux"}},
		CommandSpec{Command: "ip -brief addr", Description: "Show network interfaces and IP addresses on Linux", Keywords: []string{"ip", "network", "ip address", "网卡", "本机ip", "查看ip", "网络地址"}, Platforms: []string{"linux"}},
		CommandSpec{Command: "ifconfig | grep 'inet '", Description: "Show active IPv4 addresses on macOS", Keywords: []string{"ip", "network", "ip address", "ifconfig", "本机ip", "查看ip", "网络地址"}, Platforms: []string{"darwin"}},
		CommandSpec{Command: "launchctl list", Description: "List macOS launchd agents and background services", Keywords: []string{"launchctl", "launchd", "service", "services", "daemon", "后台服务", "系统服务", "服务状态"}, Platforms: []string{"darwin"}},
		CommandSpec{Command: "open .", Description: "Open the current directory in macOS Finder", Keywords: []string{"finder", "open folder", "访达", "打开当前目录", "打开文件夹"}, Platforms: []string{"darwin"}},
		CommandSpec{Command: "xdg-open .", Description: "Open the current directory in the Linux file manager", Keywords: []string{"open folder", "file manager", "文件管理器", "打开当前目录", "打开文件夹"}, Platforms: []string{"linux"}},
		CommandSpec{Command: "tail -f", Description: "Follow appended log output in real time", Keywords: []string{"tail", "logs", "follow", "实时日志", "跟踪日志", "看日志"}},
		CommandSpec{Command: "tar -xzvf", Description: "Extract a .tar.gz archive", Keywords: []string{"tar", "extract", "untar", "解压", "解压缩", "展开压缩包"}},
		CommandSpec{Command: "tar -czvf archive.tar.gz .", Description: "Create a .tar.gz archive from the current directory", Keywords: []string{"tar", "compress", "pack", "archive", "压缩", "打包", "归档", "做成压缩包"}},
		CommandSpec{Command: "unzip", Description: "Extract a .zip archive", Keywords: []string{"unzip", "zip", "解压", "解压缩"}},
		CommandSpec{Command: "chmod +x", Description: "Mark a script or binary as executable", Keywords: []string{"chmod", "executable", "permission", "可执行", "加执行权限", "权限"}},
		CommandSpec{Command: "npm install", Description: "Install npm dependencies", Keywords: []string{"npm", "install", "依赖安装"}, ProjectTypes: []string{"node"}},
		CommandSpec{Command: "npm run dev", Description: "Start npm development server", Keywords: []string{"dev server", "run dev", "启动前端"}, ProjectTypes: []string{"node"}},
		CommandSpec{Command: "pnpm install", Description: "Install pnpm dependencies", Keywords: []string{"pnpm", "install", "依赖安装"}, ProjectTypes: []string{"node"}},
		CommandSpec{Command: "pnpm dev", Description: "Start pnpm development server", Keywords: []string{"pnpm", "dev", "启动前端"}, ProjectTypes: []string{"node"}},
		CommandSpec{Command: "go test ./...", Description: "Run Go tests", Keywords: []string{"go", "test", "测试", "单元测试"}, ProjectTypes: []string{"go"}},
		CommandSpec{Command: "go build ./...", Description: "Build Go packages", Keywords: []string{"go", "build", "编译"}, ProjectTypes: []string{"go"}},
		CommandSpec{Command: "go run .", Description: "Run the current Go project", Keywords: []string{"go", "run", "启动", "运行项目"}, ProjectTypes: []string{"go"}},
		CommandSpec{Command: "python3 -m venv .venv", Description: "Create a Python 3 virtual environment", Keywords: []string{"python", "python3", "venv", "虚拟环境"}, ProjectTypes: []string{"python"}, Platforms: []string{"linux", "darwin"}},
		CommandSpec{Command: "python -m venv .venv", Description: "Create a Python virtual environment", Keywords: []string{"python", "venv", "虚拟环境"}, ProjectTypes: []string{"python"}, Platforms: []string{"windows"}},
		CommandSpec{Command: "pip install -r requirements.txt", Description: "Install Python dependencies", Keywords: []string{"pip", "install", "python deps"}, ProjectTypes: []string{"python"}},
		CommandSpec{Command: "cargo test", Description: "Run Rust Cargo tests", Keywords: []string{"cargo", "rust", "test", "测试", "单元测试"}, ProjectTypes: []string{"rust"}},
		CommandSpec{Command: "cargo build", Description: "Build the Rust project with Cargo", Keywords: []string{"cargo", "rust", "build", "编译"}, ProjectTypes: []string{"rust"}},
		CommandSpec{Command: "cargo run", Description: "Run the Rust project with Cargo", Keywords: []string{"cargo", "rust", "run", "启动", "运行项目"}, ProjectTypes: []string{"rust"}},
		CommandSpec{Command: "make", Description: "Run default target in Makefile", Keywords: []string{"make", "build", "编译", "构建"}, ProjectTypes: []string{"make"}},
		CommandSpec{Command: "docker ps", Description: "List running containers", Keywords: []string{"docker", "container", "容器", "有哪些", "在跑", "跑着", "容器列表"}, ProjectTypes: []string{"docker"}},
		CommandSpec{Command: "docker stop $(docker ps -q)", Description: "Stop all running containers", Keywords: []string{"docker", "stop", "停", "停了", "停止", "停掉", "全停", "关掉", "别跑了", "容器", "containers"}, ProjectTypes: []string{"docker"}},
		CommandSpec{Command: "docker rm $(docker ps -aq)", Description: "Remove all stopped containers", Keywords: []string{"docker", "rm", "remove", "删除容器", "清理容器", "清空容器"}, ProjectTypes: []string{"docker"}},
		CommandSpec{Command: "docker rmi $(docker images -q)", Description: "Remove all local images", Keywords: []string{"docker", "rmi", "删除镜像", "清理镜像", "没用的镜像"}, ProjectTypes: []string{"docker"}},
		CommandSpec{Command: "docker compose up -d", Description: "Start services in detached mode", Keywords: []string{"docker compose", "启动服务"}, ProjectTypes: []string{"docker"}},
		CommandSpec{Command: "code .", Description: "Open current folder in VS Code", Keywords: []string{"vscode", "open editor", "打开项目"}},
	)

	filtered := make([]CommandSpec, 0, len(base))
	for _, spec := range base {
		if matchesPlatform(spec.Platforms, goos) {
			filtered = append(filtered, spec)
		}
	}
	return filtered
}

func matchesPlatform(platforms []string, goos string) bool {
	if len(platforms) == 0 || strings.TrimSpace(goos) == "" {
		return true
	}
	for _, p := range platforms {
		if strings.EqualFold(p, goos) {
			return true
		}
	}
	return false
}

func packageManagerBuiltins() []CommandSpec {
	return packageManagerBuiltinsFor(activePackageManager())
}
