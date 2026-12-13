package semantic

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"os"
	"strings"
	"unicode"
)

const (
	conceptDim = 56
	ngramDim   = 96
	builtinDim = conceptDim + ngramDim
)

type conceptSpec struct {
	id      int
	weight  float32
	phrases []string
}

// builtinConcepts defines a compact bilingual (Chinese + English) semantic concept
// space tailored to terminal workflows. Each axis encodes a distinct operational
// intent so synonyms, colloquialisms, and cross-lingual phrasings align cleanly
// via cosine similarity without generating arbitrary commands.
var builtinConcepts = []conceptSpec{
	// 0: Git general
	{id: 0, weight: 0.65, phrases: []string{"git", "仓库", "代码库", "版本", "repo", "repository"}},
	// 1: Git commit / stage / save changes
	{id: 1, weight: 2.8, phrases: []string{
		"commit", "git commit", "stage", "暂存", "提交", "提交代码", "提交改动",
		"刚改的提交", "把刚改的提交", "改动提交", "修改提交", "save changes", "commit changes",
	}},
	// 2: Git diff / inspect changes
	{id: 2, weight: 2.8, phrases: []string{
		"diff", "git diff", "改动", "改了啥", "改了什么", "变更", "差异", "修改内容", "哪些改了",
		"what changed", "show changes", "unstaged", "modified", "inspect changes",
	}},
	// 3: Git status / working tree
	{id: 3, weight: 2.0, phrases: []string{
		"status", "git status", "仓库状态", "工作区", "工作树", "状态", "staus", "statu", "dirty",
	}},
	// 4: Git undo / revert / rollback commit
	{id: 4, weight: 2.5, phrases: []string{
		"revert", "reset", "rollback", "undo", "撤回", "撤销", "回滚", "回退", "退回",
		"上次提交", "上一次提交", "last commit", "previous commit", "head~1", "soft reset",
	}},
	// 5: Git pull / fetch / sync remote
	{id: 5, weight: 2.3, phrases: []string{
		"pull", "fetch", "git pull", "拉取", "拉下来", "同步", "远程最新", "最新代码",
		"pull latest", "sync remote", "fetch upstream",
	}},
	// 6: Git push / upload
	{id: 6, weight: 2.2, phrases: []string{
		"push", "git push", "推送", "推到远程", "上传代码", "push remote",
	}},
	// 7: Git branch / checkout / switch
	{id: 7, weight: 2.2, phrases: []string{
		"branch", "checkout", "switch", "分支", "切分支", "新分支", "切到新分支", "新建分支", "new branch",
	}},
	// 8: Git log / history
	{id: 8, weight: 2.1, phrases: []string{
		"log", "git log", "提交记录", "提交历史", "commit history", "recent commits", "oneline",
	}},
	// 9: Git clean / untracked temporary files
	{id: 9, weight: 2.5, phrases: []string{
		"git clean", "untracked", "未跟踪", "未追踪", "临时文件", "清理未跟踪", "dry-run", "clean -fdn", "clean untracked",
	}},
	// 10: Git stash
	{id: 10, weight: 2.2, phrases: []string{
		"stash", "git stash", "暂存修改", "临时保存", "收起改动", "stash pop",
	}},
	// 11: Network / port / process listening
	{id: 11, weight: 2.8, phrases: []string{
		"port", "端口", "占用", "占着", "监听", "listening", "lsof", "netstat", "ss", "ss -tulpn", "nettcpconnection",
		"get-nettcpconnection", "pid", "哪个进程", "端口进程", "占用端口", "占着端口", "8080", "3000", "5432",
	}},
	// 12: Process list / kill / inspect running processes
	{id: 12, weight: 1.8, phrases: []string{
		"process", "进程列表", "tasklist", "get-process", "ps aux", "top", "htop", "kill", "pkill", "killall", "stop-process", "结束进程", "运行中进程", "看进程", "查进程",
	}},
	// 13: Test / unit test
	{id: 13, weight: 2.5, phrases: []string{
		"test", "tests", "unit test", "pytest", "go test", "npm test", "pnpm test", "yarn test", "cargo test",
		"单测", "单元测试", "跑测试", "跑单测", "测试", "跑一下单测", "运行测试",
	}},
	// 14: Build / compile / package
	{id: 14, weight: 2.4, phrases: []string{
		"build", "compile", "bundle", "go build", "npm run build", "cargo build",
		"编译", "打包", "构建", "打包编译",
	}},
	// 15: Run / start dev server / app
	{id: 15, weight: 2.1, phrases: []string{
		"go run", "npm run dev", "pnpm dev", "yarn dev", "run project", "start server", "dev server", "启动", "运行项目", "跑起来",
	}},
	// 16: Disk / storage / space usage
	{id: 16, weight: 2.5, phrases: []string{
		"disk", "storage", "space", "df", "du", "psdrive", "get-psdrive", "volume", "容量", "磁盘",
		"硬盘", "空间", "还剩多少", "磁盘空间", "disk usage", "disk space", "free space",
	}},
	// 17: Memory / RAM usage
	{id: 17, weight: 2.3, phrases: []string{
		"memory", "ram", "free -h", "vm_stat", "内存", "剩余内存", "内存占用", "get-ciminstance", "win32_operatingsystem",
	}},
	// 18: Large files / sort by size
	{id: 18, weight: 2.6, phrases: []string{
		"large", "big", "biggest", "largest", "size", "length", "sort -hr", "sort-object length",
		"大文件", "占空间", "最大的文件", "按大小", "large files", "big files", "file size",
	}},
	// 19: Docker / containers
	{id: 19, weight: 2.4, phrases: []string{
		"docker", "doker", "dockr", "container", "containers", "容器", "镜像", "compose", "docker ps", "docker compose",
	}},
	// 20: Package install / dependencies
	{id: 20, weight: 2.1, phrases: []string{
		"install", "deps", "dependencies", "package", "winget", "brew", "apt", "dnf", "pacman", "zypper", "apk", "pip", "npm install", "pnpm install", "bun install",
		"安装", "装一下", "依赖", "装包",
	}},
	// 21: Package uninstall / remove app
	{id: 21, weight: 2.2, phrases: []string{
		"uninstall", "卸载", "移除软件", "brew uninstall", "winget uninstall", "apt remove", "dnf remove", "pacman -rns", "zypper remove", "apk del",
	}},
	// 22: Package upgrade / update
	{id: 22, weight: 2.1, phrases: []string{
		"upgrade", "update", "升级", "更新软件", "winget upgrade", "brew upgrade", "apt upgrade", "dnf upgrade", "pacman -syu", "zypper update", "apk upgrade",
	}},
	// 23: File search / grep text inside files
	{id: 23, weight: 2.2, phrases: []string{
		"grep", "rg", "ripgrep", "select-string", "findstr", "搜索内容", "查内容", "搜文本", "search text", "inside files",
	}},
	// 24: List files / directory listing
	{id: 24, weight: 2.0, phrases: []string{
		"ls", "dir", "get-childitem", "列出文件", "查看目录", "文件列表", "list files", "list directory",
	}},
	// 25: Change directory
	{id: 25, weight: 2.1, phrases: []string{
		"cd", "set-location", "进入目录", "切换目录", "change directory", "go to folder",
	}},
	// 26: Read / inspect file content
	{id: 26, weight: 2.1, phrases: []string{
		"cat", "get-content", "bat", "less", "读取文件", "查看文件", "打开文件", "read file",
	}},
	// 27: Editor / IDE
	{id: 27, weight: 2.2, phrases: []string{
		"vscode", "vs code", "code .", "editor", "编辑器", "打开项目", "open editor",
	}},
	// 28: Go ecosystem
	{id: 28, weight: 0.7, phrases: []string{"golang", "go.mod", "go test", "go build", "go run", "go vet", "go mod"}},
	// 29: Node / frontend ecosystem
	{id: 29, weight: 0.7, phrases: []string{"node", "npm", "pnpm", "yarn", "package.json", "前端"}},
	// 30: Python ecosystem
	{id: 30, weight: 0.7, phrases: []string{"python", "pip", "venv", "pytest", "requirements.txt"}},
	// 31: Kubernetes / cluster
	{id: 31, weight: 2.0, phrases: []string{"kubectl", "k8s", "pod", "pods", "deployment", "cluster", "集群"}},
	// 32: Dangerous recursive delete (for risk-preserving recall of existing history/templates ONLY)
	{id: 32, weight: 2.6, phrases: []string{
		"rm -rf", "rm -fr", "remove-item -recurse", "rmdir /s", "del /s",
		"全删", "全删了", "删掉整个目录", "清空目录", "强制删除", "彻底删除", "delete everything", "wipe folder", "wipe directory", "delete all files",
	}},
	// 33: Dangerous disk format / wipe
	{id: 33, weight: 2.8, phrases: []string{
		"format", "format-volume", "clear-disk", "mkfs", "mkfs.ext4", "mkfs.xfs", "diskpart", "dd if=",
		"格式化", "格盘", "格式化这块盘", "清空磁盘", "wipe disk", "format drive", "format disk",
	}},
	// 34: SSH / remote server
	{id: 34, weight: 2.0, phrases: []string{"ssh", "scp", "rsync", "远程登录", "连接服务器", "传文件"}},
	// 35: Archive / zip / tar (generic archive noun, direction-neutral)
	{id: 35, weight: 2.1, phrases: []string{"tar", "zip", "gzip", "archive", "压缩包", "归档文件"}},
	// 36: HTTP / curl / network request
	{id: 36, weight: 2.0, phrases: []string{"curl", "wget", "http", "接口", "请求", "下载", "invoke-webrequest", "ping"}},
	// 37: Environment / PATH / config
	{id: 37, weight: 1.8, phrases: []string{"env", "path", "环境变量", "配置", "config", "export"}},
	// 38: Permissions / chmod / chown
	{id: 38, weight: 2.0, phrases: []string{"chmod", "chown", "权限", "可执行", "permission"}},
	// 39: Clean / prune / cache
	{id: 39, weight: 1.9, phrases: []string{"clean", "prune", "清理", "清除", "垃圾", "缓存", "cache"}},
	// 40: Context signal: git dirty / uncommitted changes
	{id: 40, weight: 1.6, phrases: []string{"ctx:git_dirty", "刚改", "修改的文件", "未提交", "local changes", "modified files"}},
	// 41: Context signal: git untracked
	{id: 41, weight: 1.6, phrases: []string{"ctx:git_untracked", "未跟踪文件", "untracked files"}},
	// 42: Context signal: project go
	{id: 42, weight: 1.1, phrases: []string{"ctx:proj_go"}},
	// 43: Context signal: project node
	{id: 43, weight: 1.1, phrases: []string{"ctx:proj_node"}},
	// 44: Context signal: project python
	{id: 44, weight: 1.1, phrases: []string{"ctx:proj_python"}},
	// 45: Context signal: project docker
	{id: 45, weight: 1.1, phrases: []string{"ctx:proj_docker"}},
	// 46: Context signal: project git
	{id: 46, weight: 0.8, phrases: []string{"ctx:proj_git"}},
	// 47: Typo-resilient CLI command family hints
	{id: 47, weight: 1.2, phrases: []string{"cli_command_typo"}},
	// 48: System services / daemon management (systemd, launchd, brew services)
	{id: 48, weight: 2.4, phrases: []string{
		"systemctl", "systemd", "launchctl", "launchd", "brew services", "service", "services", "daemon",
		"后台服务", "系统服务", "服务状态", "运行的服务", "守护进程", "list services",
	}},
	// 49: System / service logs (journalctl, tail -f)
	{id: 49, weight: 2.4, phrases: []string{
		"journalctl", "tail -f", "service logs", "system logs", "syslog", "看日志", "查日志", "系统日志", "服务日志", "实时日志", "跟踪日志", "follow logs",
	}},
	// 50: Network interface / local IP address (ip addr, ifconfig)
	{id: 50, weight: 2.4, phrases: []string{
		"ip addr", "ip -brief addr", "ifconfig", "inet", "ip address", "本机ip", "查看ip", "查ip", "内网ip", "网卡", "网络地址", "my ip", "local ip",
	}},
	// 51: Open folder in desktop file manager (Finder / xdg-open)
	{id: 51, weight: 2.3, phrases: []string{
		"open .", "xdg-open", "finder", "访达", "文件管理器", "打开当前目录", "打开文件夹", "open folder", "open in finder",
	}},
	// 52: Rust / Cargo ecosystem
	{id: 52, weight: 0.9, phrases: []string{"rust", "cargo", "cargo.toml", "cargo test", "cargo build", "cargo run"}},
	// 53: macOS / Linux package cache & maintenance
	{id: 53, weight: 2.0, phrases: []string{"brew cleanup", "brew list", "apt autoremove", "清理缓存", "清理依赖", "已安装软件", "软件列表"}},
	// 54: Compression direction (create an archive) — kept separate from 55 so
	// "压缩" can never resolve to an extract command.
	{id: 54, weight: 2.6, phrases: []string{
		"压缩", "打包", "做成压缩包", "创建压缩包", "compress", "pack", "zip -r", "tar czvf",
	}},
	// 55: Extraction direction (open an archive).
	{id: 55, weight: 2.6, phrases: []string{
		"解压", "解压缩", "展开压缩包", "untar", "unzip", "extract", "tar xzvf",
	}},
}

// knownCLITokens are common command tokens used for fast edit-distance typo recovery.
var knownCLITokens = []string{
	"git", "status", "diff", "commit", "checkout", "branch", "pull", "push", "stash", "revert", "reset", "clean", "clone", "log",
	"docker", "compose", "ps", "images", "logs", "exec", "prune",
	"kubectl", "get", "pods", "describe", "apply",
	"go", "test", "build", "run", "vet", "mod",
	"npm", "pnpm", "yarn", "bun", "install", "dev",
	"python", "python3", "pytest", "pip", "cargo", "make",
	"brew", "apt", "dnf", "pacman", "zypper", "apk",
	"systemctl", "journalctl", "launchctl", "ifconfig", "vm_stat", "tail", "chmod", "chown",
	"grep", "find", "ls", "cat", "cd", "df", "du", "lsof", "netstat", "ss", "curl", "tar", "ssh",
}

// BuiltinEmbedder is a zero-dependency, 100% offline, deterministic bilingual
// semantic encoder that runs in sub-millisecond time across Windows/Linux/macOS.
type BuiltinEmbedder struct{}

func NewBuiltinEmbedder() *BuiltinEmbedder {
	return &BuiltinEmbedder{}
}

func (b *BuiltinEmbedder) ModelID() string { return DefaultBuiltinModelID }
func (b *BuiltinEmbedder) Backend() string { return "builtin-offline" }
func (b *BuiltinEmbedder) Dim() int        { return builtinDim }
func (b *BuiltinEmbedder) Close() error    { return nil }

func (b *BuiltinEmbedder) Embed(text string) ([]float32, error) {
	vec := make([]float32, builtinDim)
	raw := strings.ToLower(strings.TrimSpace(text))
	if raw == "" {
		return vec, nil
	}

	// Recover single/double-character typos on ASCII command tokens (e.g., "doker ps", "git staus").
	enriched := expandTypoTokens(raw)
	norm := normalizeForSemantic(enriched)

	// 1. Bilingual concept projection (dimensions 0..conceptDim-1).
	conceptHits := 0
	for _, spec := range builtinConcepts {
		var best float32
		for _, phrase := range spec.phrases {
			p := strings.ToLower(phrase)
			if matchConceptPhrase(enriched, norm, p) {
				if spec.weight > best {
					best = spec.weight
				}
			}
		}
		if best > 0 {
			vec[spec.id] += best
			conceptHits++
		}
	}

	// 2. Character + word n-gram hashed dense projection (dimensions conceptDim..builtinDim-1).
	// Weight scales down when strong semantic concepts already fired so synonym alignment
	// dominates over incidental character overlap, while preserving typo & unseen token matching.
	ngramScale := float32(0.28)
	if conceptHits == 0 {
		ngramScale = 1.0
	}
	addHashedFeatures(vec[conceptDim:], norm, ngramScale)

	return normalizeL2(vec), nil
}

func expandTypoTokens(input string) string {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return input
	}
	var extras []string
	for _, field := range fields {
		clean := strings.Trim(field, "\"'`.,;:!?()[]{}")
		if len(clean) < 4 || !isPureASCIIAlpha(clean) {
			continue
		}
		if isCommonEnglishWord(clean) {
			continue
		}
		if best, dist := nearestCLIToken(clean); best != "" && dist > 0 && dist <= maxTypoDistance(len(clean)) {
			extras = append(extras, best)
		}
	}
	if len(extras) == 0 {
		return input
	}
	return input + " " + strings.Join(extras, " ")
}

func isCommonEnglishWord(token string) bool {
	switch token {
	case "latest", "last", "changes", "change", "check", "show", "list", "files", "file", "folder",
		"current", "directory", "running", "server", "local", "remote", "space", "usage", "large",
		"remove", "delete", "clean", "update", "upgrade", "search", "open", "read", "save", "undo",
		"previous", "create", "switch", "process", "memory", "disk", "port", "build", "project",
		"packages", "package", "containers", "container", "working", "tree", "format", "drive":
		return true
	default:
		return false
	}
}

func nearestCLIToken(token string) (string, int) {
	best := ""
	bestDist := 99
	for _, candidate := range knownCLITokens {
		if candidate == token {
			return candidate, 0
		}
		diffLen := len(candidate) - len(token)
		if diffLen < -2 || diffLen > 2 {
			continue
		}
		d := damerauLevenshtein(token, candidate)
		if d < bestDist {
			bestDist = d
			best = candidate
		}
	}
	return best, bestDist
}

func maxTypoDistance(length int) int {
	if length <= 4 {
		return 1
	}
	return 2
}

func isPureASCIIAlpha(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 'a' || c > 'z' {
			return false
		}
	}
	return true
}

func damerauLevenshtein(a, b string) int {
	la, lb := len(a), len(b)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}
	prev2 := make([]int, lb+1)
	prev1 := make([]int, lb+1)
	curr := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev1[j] = j
	}
	for i := 1; i <= la; i++ {
		curr[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			m := prev1[j] + 1
			if curr[j-1]+1 < m {
				m = curr[j-1] + 1
			}
			if prev1[j-1]+cost < m {
				m = prev1[j-1] + cost
			}
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				if prev2[j-2]+1 < m {
					m = prev2[j-2] + 1
				}
			}
			curr[j] = m
		}
		copy(prev2, prev1)
		copy(prev1, curr)
	}
	return prev1[lb]
}

func normalizeForSemantic(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := true
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ':' || r == '_' || r == '-' || r == '.' {
			b.WriteRune(unicode.ToLower(r))
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

func matchConceptPhrase(enriched string, norm string, phrase string) bool {
	if phrase == "" {
		return false
	}
	// CJK or ctx-prefixed phrases can be matched via substring safely.
	if strings.HasPrefix(phrase, "ctx:") || hasHanRune(phrase) {
		return strings.Contains(enriched, phrase) || strings.Contains(norm, phrase)
	}
	// ASCII phrases (single or multi-word) must align on token boundaries so
	// "test" does not match inside "latest", "ss" does not match "process", etc.
	paddedNorm := " " + norm + " "
	if strings.Contains(paddedNorm, " "+phrase+" ") {
		return true
	}
	paddedEnriched := " " + normalizeForSemantic(enriched) + " "
	return strings.Contains(paddedEnriched, " "+phrase+" ")
}

func hasHanRune(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func addHashedFeatures(dst []float32, text string, scale float32) {
	dim := len(dst)
	if dim == 0 || text == "" {
		return
	}

	// Word-level features.
	for _, tok := range strings.Fields(text) {
		if strings.HasPrefix(tok, "ctx:") {
			continue
		}
		idx, sign := hashBucket("w:"+tok, dim)
		dst[idx] += sign * scale * 1.15

		// ASCII character 3-grams for subword/typo resilience.
		if isPureASCIIAlpha(tok) && len(tok) >= 3 {
			for i := 0; i+3 <= len(tok); i++ {
				idx3, sign3 := hashBucket("c3:"+tok[i:i+3], dim)
				dst[idx3] += sign3 * scale * 0.45
			}
		}
	}

	// CJK character unigrams and bigrams.
	var han []rune
	for _, r := range text {
		if unicode.Is(unicode.Han, r) {
			han = append(han, r)
		}
	}
	for i := 0; i < len(han); i++ {
		idx1, sign1 := hashBucket("h1:"+string(han[i]), dim)
		dst[idx1] += sign1 * scale * 0.25
		if i+1 < len(han) {
			idx2, sign2 := hashBucket("h2:"+string(han[i:i+2]), dim)
			dst[idx2] += sign2 * scale * 0.55
		}
	}
}

func hashBucket(feature string, dim int) (int, float32) {
	h := fnv.New64a()
	_, _ = h.Write([]byte(feature))
	sum := h.Sum64()
	idx := int(sum % uint64(dim))
	if (sum>>63)&1 == 1 {
		return idx, -1
	}
	return idx, 1
}

// StaticJSONEmbedder loads a lightweight offline static token embedding table
// exported as JSON (optional user-supplied local model without ONNX Runtime).
type StaticJSONEmbedder struct {
	modelID string
	dim     int
	vectors map[string][]float32
}

type staticJSONModelFile struct {
	ModelID string               `json:"model_id"`
	Dim     int                  `json:"dim"`
	Vectors map[string][]float32 `json:"vectors"`
}

func loadStaticJSONModel(path string, expectedSHA256 string) (*StaticJSONEmbedder, error) {
	digest, err := VerifyFileSHA256(path, expectedSHA256)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var parsed staticJSONModelFile
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, fmt.Errorf("parse static model json: %w", err)
	}
	if parsed.Dim <= 0 || len(parsed.Vectors) == 0 {
		return nil, fmt.Errorf("invalid static model json: empty vectors or dim")
	}
	modelID := strings.TrimSpace(parsed.ModelID)
	if modelID == "" {
		modelID = "static-json-" + digest[:12]
	}
	return &StaticJSONEmbedder{
		modelID: modelID,
		dim:     parsed.Dim,
		vectors: parsed.Vectors,
	}, nil
}

func (s *StaticJSONEmbedder) ModelID() string { return s.modelID }
func (s *StaticJSONEmbedder) Backend() string { return "local-static-json" }
func (s *StaticJSONEmbedder) Dim() int        { return s.dim }
func (s *StaticJSONEmbedder) Close() error    { return nil }

func (s *StaticJSONEmbedder) Embed(text string) ([]float32, error) {
	out := make([]float32, s.dim)
	norm := normalizeForSemantic(expandTypoTokens(strings.ToLower(strings.TrimSpace(text))))
	if norm == "" {
		return out, nil
	}
	matched := 0
	for _, tok := range strings.Fields(norm) {
		if vec, ok := s.vectors[tok]; ok && len(vec) == s.dim {
			for i := range out {
				out[i] += vec[i]
			}
			matched++
		}
	}
	// Also check CJK bigrams/unigrams in static vocabulary.
	var han []rune
	for _, r := range norm {
		if unicode.Is(unicode.Han, r) {
			han = append(han, r)
		}
	}
	for i := 0; i < len(han); i++ {
		if i+1 < len(han) {
			if vec, ok := s.vectors[string(han[i:i+2])]; ok && len(vec) == s.dim {
				for d := range out {
					out[d] += vec[d]
				}
				matched++
			}
		}
		if vec, ok := s.vectors[string(han[i])]; ok && len(vec) == s.dim {
			for d := range out {
				out[d] += vec[d] * 0.5
			}
			matched++
		}
	}
	if matched == 0 {
		// Deterministic non-zero fallback norm avoided so unrelated text scores 0.
		return out, nil
	}
	var sum float64
	for _, v := range out {
		sum += float64(v) * float64(v)
	}
	if sum <= 1e-12 {
		return out, nil
	}
	inv := float32(1.0 / math.Sqrt(sum))
	for i := range out {
		out[i] *= inv
	}
	return out, nil
}
