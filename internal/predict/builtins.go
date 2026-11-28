package predict

import "runtime"

type CommandSpec struct {
	Command      string
	Description  string
	Keywords     []string
	ProjectTypes []string
}

func Builtins() []CommandSpec {
	base := packageManagerBuiltins()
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
		CommandSpec{Command: "Get-PSDrive -PSProvider FileSystem", Description: "Show disk usage and free space on drives", Keywords: []string{"disk", "storage", "space", "磁盘", "硬盘", "空间", "还剩多少", "disk usage", "内存"}},
		CommandSpec{Command: "df -h", Description: "Show filesystem disk space usage", Keywords: []string{"disk", "storage", "space", "磁盘", "硬盘", "空间", "还剩多少", "disk usage", "free space"}},
		CommandSpec{Command: "free -h", Description: "Show system memory usage", Keywords: []string{"memory", "ram", "内存", "剩余内存", "还剩多少"}},
		CommandSpec{Command: "Get-CimInstance Win32_OperatingSystem | Select-Object FreePhysicalMemory,TotalVisibleMemorySize", Description: "Show Windows memory usage and remaining RAM", Keywords: []string{"memory", "ram", "内存", "剩余内存", "还剩多少"}},
		CommandSpec{Command: "Get-ChildItem -File -Recurse | Sort-Object Length -Descending | Select-Object -First 20 FullName,Length", Description: "Find largest files in the current directory", Keywords: []string{"large files", "big files", "大文件", "按大小", "file size", "largest"}},
		CommandSpec{Command: "du -sh * | sort -hr | head -n 20", Description: "Find largest files and folders in the current directory", Keywords: []string{"large files", "big files", "大文件", "按大小", "file size", "disk usage", "largest"}},
		CommandSpec{Command: "npm install", Description: "Install npm dependencies", Keywords: []string{"npm", "install", "依赖安装"}, ProjectTypes: []string{"node"}},
		CommandSpec{Command: "npm run dev", Description: "Start npm development server", Keywords: []string{"dev server", "run dev", "启动前端"}, ProjectTypes: []string{"node"}},
		CommandSpec{Command: "pnpm install", Description: "Install pnpm dependencies", Keywords: []string{"pnpm", "install", "依赖安装"}, ProjectTypes: []string{"node"}},
		CommandSpec{Command: "pnpm dev", Description: "Start pnpm development server", Keywords: []string{"pnpm", "dev", "启动前端"}, ProjectTypes: []string{"node"}},
		CommandSpec{Command: "go test ./...", Description: "Run Go tests", Keywords: []string{"go", "test", "测试", "单元测试"}, ProjectTypes: []string{"go"}},
		CommandSpec{Command: "go build ./...", Description: "Build Go packages", Keywords: []string{"go", "build", "编译"}, ProjectTypes: []string{"go"}},
		CommandSpec{Command: "go run .", Description: "Run the current Go project", Keywords: []string{"go", "run", "启动", "运行项目"}, ProjectTypes: []string{"go"}},
		CommandSpec{Command: "python -m venv .venv", Description: "Create a Python virtual environment", Keywords: []string{"python", "venv", "虚拟环境"}, ProjectTypes: []string{"python"}},
		CommandSpec{Command: "pip install -r requirements.txt", Description: "Install Python dependencies", Keywords: []string{"pip", "install", "python deps"}, ProjectTypes: []string{"python"}},
		CommandSpec{Command: "docker ps", Description: "List running containers", Keywords: []string{"docker", "container", "容器"}, ProjectTypes: []string{"docker"}},
		CommandSpec{Command: "docker compose up -d", Description: "Start services in detached mode", Keywords: []string{"docker compose", "启动服务"}, ProjectTypes: []string{"docker"}},
		CommandSpec{Command: "code .", Description: "Open current folder in VS Code", Keywords: []string{"vscode", "open editor", "打开项目"}},
	)
	return base
}

func packageManagerBuiltins() []CommandSpec {
	switch runtime.GOOS {
	case "darwin":
		return []CommandSpec{
			{Command: "brew search", Description: "Search for a package in Homebrew", Keywords: []string{"search", "find", "package", "软件", "搜索", "查找"}},
			{Command: "brew install", Description: "Install a package with Homebrew", Keywords: []string{"install", "package", "app", "软件", "安装"}},
			{Command: "brew upgrade", Description: "Upgrade packages with Homebrew", Keywords: []string{"upgrade", "update", "升级", "更新"}},
			{Command: "brew uninstall", Description: "Uninstall a package with Homebrew", Keywords: []string{"uninstall", "remove", "卸载", "删除"}},
		}
	case "linux":
		return []CommandSpec{
			{Command: "apt search", Description: "Search for a package with apt", Keywords: []string{"search", "find", "package", "软件", "搜索", "查找"}},
			{Command: "sudo apt install", Description: "Install a package with apt", Keywords: []string{"install", "package", "app", "软件", "安装"}},
			{Command: "sudo apt upgrade", Description: "Upgrade packages with apt", Keywords: []string{"upgrade", "update", "升级", "更新"}},
			{Command: "sudo apt remove", Description: "Remove a package with apt", Keywords: []string{"uninstall", "remove", "卸载", "删除"}},
		}
	default:
		return []CommandSpec{
			{Command: "winget search", Description: "Search for a package in winget", Keywords: []string{"search", "find", "package", "软件", "搜索", "查找"}},
			{Command: "winget install", Description: "Install a package with winget", Keywords: []string{"install", "package", "app", "软件", "安装"}},
			{Command: "winget upgrade --all", Description: "Upgrade all packages with winget", Keywords: []string{"upgrade", "update", "升级", "更新"}},
			{Command: "winget uninstall", Description: "Uninstall a package with winget", Keywords: []string{"uninstall", "remove", "卸载", "删除"}},
		}
	}
}
