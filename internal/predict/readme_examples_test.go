package predict

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/hailuo1122/cliai-semantic/internal/project"
	"github.com/hailuo1122/cliai-semantic/internal/semantic"
)

// TestReadmeExamplesKeepWorking guards every copy-paste example printed in
// README.md / README_EN.md. The README is the product's front page, so an
// example that no longer reproduces is a documentation bug that must fail CI.
func TestReadmeExamplesKeepWorking(t *testing.T) {
	shell := "bash"
	if runtime.GOOS == "windows" {
		shell = "powershell"
	}

	cases := []struct {
		name string
		// query is copied verbatim from the README.
		query string
		// wantAny accepts several valid commands (platform / package-manager differences).
		wantAny []string
		// forbidden must never appear in the winning command.
		forbidden []string
		skipOn    string
	}{
		{name: "commit", query: "把刚改的提交了", wantAny: []string{"git commit"}},
		{name: "undo_commit", query: "撤回上次提交", wantAny: []string{"git reset --soft HEAD~1"}},
		{name: "run_tests", query: "跑一下单测", wantAny: []string{"go test"}},
		{name: "install_package", query: "安装 ripgrep", wantAny: []string{"install ripgrep", "install ripgrep"}},
		{name: "git_typo", query: "git staus", wantAny: []string{"git status"}},
		{name: "docker_typo", query: "doker ps", wantAny: []string{"docker ps"}},
		{name: "service_status", query: "看看后台服务状态", wantAny: []string{"systemctl", "launchctl", "brew services", "Get-Service"}},
		{name: "compress", query: "压缩一下这个文件夹", wantAny: []string{"tar -c", "zip -r"}, forbidden: []string{"tar -x", "unzip"}},
		{name: "extract", query: "解压这个压缩包", wantAny: []string{"tar -x", "unzip"}, forbidden: []string{"tar -c"}},
		{name: "stop_containers", query: "把这堆容器全停了", wantAny: []string{"docker stop"}, forbidden: []string{"docker ps"}},
		{name: "list_containers", query: "看看有哪些容器在跑", wantAny: []string{"docker ps"}, forbidden: []string{"docker stop", "docker rm"}},
	}

	ctx := project.Context{CWD: "/tmp", ProjectTypes: []string{"git", "go", "docker"}, IsGitRepo: true}
	mgr := semantic.NewManager(semantic.Options{
		CachePath: filepath.Join(t.TempDir(), "semantic_cache.json"),
		Threshold: 0.55,
	})
	defer mgr.Close()
	engine := NewWithSemantic(mgr)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.skipOn != "" && runtime.GOOS == tc.skipOn {
				t.Skipf("example is documented as unavailable on %s", tc.skipOn)
			}
			candidates := engine.Predict(Request{
				Query:             tc.query,
				Shell:             shell,
				Limit:             5,
				Project:           ctx,
				SemanticEnabled:   true,
				SemanticThreshold: 0.55,
				SemanticManager:   mgr,
			}, nil)
			if len(candidates) == 0 {
				t.Fatalf("README example %q produced no suggestion", tc.query)
			}
			top := candidates[0].Command
			for _, forbidden := range tc.forbidden {
				if top == forbidden || strings.HasPrefix(top, forbidden+" ") {
					t.Fatalf("README example %q resolved to a command with the opposite meaning: %q (all: %s)", tc.query, top, describeCandidates(candidates))
				}
			}
			for _, want := range tc.wantAny {
				if strings.Contains(top, want) {
					return
				}
			}
			t.Fatalf("README example %q resolved to %q, want one of %v (all: %s)", tc.query, top, tc.wantAny, describeCandidates(candidates))
		})
	}
}

func describeCandidates(candidates []Candidate) string {
	parts := make([]string, 0, len(candidates))
	for _, c := range candidates {
		parts = append(parts, c.Command+"|"+c.Source)
	}
	return strings.Join(parts, " , ")
}
