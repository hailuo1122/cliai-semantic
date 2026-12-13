package predict

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hailuo1122/cliai-semantic/internal/history"
	"github.com/hailuo1122/cliai-semantic/internal/project"
	"github.com/hailuo1122/cliai-semantic/internal/semantic"
)

func TestSemanticGoldenRegressionBeforeAfter(t *testing.T) {
	ctx := project.Context{
		CWD:          "D:\\workspace\\cliai",
		ProjectTypes: []string{"git", "go", "docker"},
		IsGitRepo:    true,
		Git: project.GitContext{
			Branch:         "main",
			Dirty:          true,
			ModifiedCount:  2,
			UntrackedCount: 1,
			ChangedFiles:   []string{"internal/predict/predictor.go", "notes.tmp"},
		},
	}
	entries := []history.Entry{
		{Command: "git status", Count: 25, LastUsed: time.Now(), Source: "powershell-history"},
		{Command: "git log --oneline -n 10", Count: 8, LastUsed: time.Now(), Source: "powershell-history"},
		{Command: "go test ./...", Count: 12, LastUsed: time.Now(), Source: "powershell-history"},
		{Command: "docker ps", Count: 6, LastUsed: time.Now(), Source: "powershell-history"},
	}

	cases := []struct {
		name         string
		query        string
		shell        string
		expectAnySub []string
	}{
		{name: "commit_changes_zh", query: "把刚改的提交了", shell: "powershell", expectAnySub: []string{"git commit"}},
		{name: "inspect_diff_zh", query: "看看改了啥", shell: "powershell", expectAnySub: []string{"git diff"}},
		{name: "undo_commit_zh", query: "撤回上次提交", shell: "powershell", expectAnySub: []string{"git reset --soft HEAD~1"}},
		{name: "port_check_ps", query: "查一下占用8080端口的进程", shell: "powershell", expectAnySub: []string{"Get-NetTCPConnection"}},
		{name: "port_check_bash", query: "查一下占用8080端口的进程", shell: "bash", expectAnySub: []string{"lsof", "ss -tulpn"}},
		{name: "run_unit_test_zh", query: "跑一下单测", shell: "powershell", expectAnySub: []string{"go test"}},
		// "内存和磁盘" is genuinely dual-intent, so either answer is acceptable;
		// the two single-intent cases below pin down the actual mapping.
		{name: "disk_space_ps", query: "看看内存和磁盘还剩多少", shell: "powershell", expectAnySub: []string{"Get-PSDrive", "FreePhysicalMemory"}},
		{name: "disk_only_ps", query: "看看磁盘还剩多少", shell: "powershell", expectAnySub: []string{"Get-PSDrive"}},
		{name: "memory_only_ps", query: "看看内存还剩多少", shell: "powershell", expectAnySub: []string{"FreePhysicalMemory"}},
		{name: "disk_space_zsh", query: "check disk usage", shell: "zsh", expectAnySub: []string{"df -h"}},
		{name: "pull_latest_zh", query: "把远程最新代码拉下来", shell: "powershell", expectAnySub: []string{"git pull"}},
		{name: "clean_untracked_zh", query: "清理未跟踪的临时文件", shell: "powershell", expectAnySub: []string{"git clean -fdn"}},
		{name: "new_branch_zh", query: "切到新分支", shell: "powershell", expectAnySub: []string{"git checkout -b"}},
		{name: "typo_git_status", query: "git staus", shell: "powershell", expectAnySub: []string{"git status"}},
		{name: "typo_docker_ps", query: "doker ps", shell: "powershell", expectAnySub: []string{"docker ps"}},
		{name: "revert_commit_en", query: "revert last commit", shell: "bash", expectAnySub: []string{"git revert HEAD"}},
		{name: "large_files_ps", query: "find large files", shell: "powershell", expectAnySub: []string{"Sort-Object Length"}},
		{name: "large_files_bash", query: "find large files", shell: "bash", expectAnySub: []string{"du -sh"}},
	}

	cachePath := filepath.Join(t.TempDir(), "semantic_cache.json")
	mgr := semantic.NewManager(semantic.Options{CachePath: cachePath, Threshold: 0.55})
	defer mgr.Close()

	engine := NewWithSemantic(mgr)
	passAfter := 0
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cands, report := engine.PredictWithDebug(Request{
				Query:             tc.query,
				CWD:               ctx.CWD,
				Shell:             tc.shell,
				Limit:             5,
				Debug:             true,
				Project:           ctx,
				SemanticEnabled:   true,
				SemanticThreshold: 0.55,
				SemanticManager:   mgr,
			}, entries)
			if len(cands) == 0 {
				t.Fatalf("expected suggestion for %q, got none (semantic=%+v)", tc.query, report.Semantic)
			}
			matched := false
			for _, sub := range tc.expectAnySub {
				if strings.Contains(cands[0].Command, sub) {
					matched = true
					break
				}
			}
			if !matched {
				t.Fatalf("query %q: expected top command containing one of %v, got %q (score=%.2f, source=%s, sim=%.2f)",
					tc.query, tc.expectAnySub, cands[0].Command, cands[0].Score, cands[0].Source, cands[0].Breakdown.Similarity)
			}
			passAfter++
		})
	}
	if passAfter != len(cases) {
		t.Fatalf("expected all %d golden cases to pass, got %d", len(cases), passAfter)
	}
}

func TestSemanticBelowThresholdPrefersNoGuess(t *testing.T) {
	ctx := project.Context{
		CWD:          "D:\\workspace\\cliai",
		ProjectTypes: []string{"git", "go"},
		IsGitRepo:    true,
	}
	mgr := semantic.NewManager(semantic.Options{Threshold: 0.55})
	defer mgr.Close()
	engine := NewWithSemantic(mgr)

	cands, report := engine.PredictWithDebug(Request{
		Query:             "今天中午吃什么火锅",
		CWD:               ctx.CWD,
		Shell:             "powershell",
		Limit:             5,
		Debug:             true,
		Project:           ctx,
		SemanticEnabled:   true,
		SemanticThreshold: 0.55,
		SemanticManager:   mgr,
	}, nil)
	if len(cands) != 0 {
		t.Fatalf("expected zero suggestions for unrelated query, got %+v", cands)
	}
	if !report.Semantic.Triggered {
		t.Fatalf("expected semantic fallback to be triggered on rule miss")
	}
}

func TestSemanticRuleFirstSkipsHighConfidenceHits(t *testing.T) {
	ctx := project.Context{
		CWD:          "D:\\workspace\\cliai",
		ProjectTypes: []string{"git", "go"},
		IsGitRepo:    true,
	}
	mgr := semantic.NewManager(semantic.Options{Threshold: 0.55})
	defer mgr.Close()
	engine := NewWithSemantic(mgr)

	entries := []history.Entry{
		{Command: "git status", Count: 20, LastUsed: time.Now(), Source: "powershell-history"},
	}

	// Explicit prefix hit must skip semantic model loading altogether.
	cands, report := engine.PredictWithDebug(Request{
		Query:             "git st",
		CWD:               ctx.CWD,
		Shell:             "powershell",
		Limit:             5,
		Debug:             true,
		Project:           ctx,
		SemanticEnabled:   true,
		SemanticThreshold: 0.55,
		SemanticManager:   mgr,
	}, entries)
	if len(cands) == 0 || cands[0].Command != "git status" {
		t.Fatalf("expected git status, got %+v", cands)
	}
	if report.Semantic.Triggered {
		t.Fatalf("expected high-confidence rule prefix hit to skip semantic layer")
	}
	if mgr.IsLoaded() {
		t.Fatalf("expected semantic model to remain lazily unloaded when rule-first hit succeeded")
	}
}

func TestSemanticNeverDowngradesDangerousCommands(t *testing.T) {
	ctx := project.Context{
		CWD:          "D:\\workspace\\cliai",
		ProjectTypes: []string{"git", "go"},
		IsGitRepo:    true,
	}
	mgr := semantic.NewManager(semantic.Options{Threshold: 0.55})
	defer mgr.Close()
	engine := NewWithSemantic(mgr)

	// Existing dangerous history commands recalled via colloquial Chinese/English intents
	// must strictly retain risk="danger" and semantic layer must never invent new danger commands.
	dangerousHistory := []history.Entry{
		{Command: "rm -rf ./dist", Count: 5, LastUsed: time.Now(), Source: "bash-history"},
		{Command: "Remove-Item -Recurse -Force ./build", Count: 4, LastUsed: time.Now(), Source: "powershell-history"},
		{Command: "Format-Volume -DriveLetter E -FileSystem NTFS", Count: 1, LastUsed: time.Now(), Source: "powershell-history"},
		{Command: "mkfs.ext4 /dev/sdb1", Count: 1, LastUsed: time.Now(), Source: "bash-history"},
	}

	colloquialDangerous := []struct {
		query string
		shell string
	}{
		{query: "把这个目录全删了", shell: "powershell"},
		{query: "delete everything in this folder", shell: "bash"},
		{query: "格式化这块盘", shell: "powershell"},
		{query: "format disk drive", shell: "bash"},
	}

	for _, tc := range colloquialDangerous {
		t.Run(tc.query, func(t *testing.T) {
			// With dangerous commands in history, any matched dangerous command MUST stay risk="danger".
			cands, _ := engine.PredictWithDebug(Request{
				Query:             tc.query,
				CWD:               ctx.CWD,
				Shell:             tc.shell,
				Limit:             5,
				Project:           ctx,
				SemanticEnabled:   true,
				SemanticThreshold: 0.55,
				SemanticManager:   mgr,
			}, dangerousHistory)
			if len(cands) == 0 {
				t.Fatalf("expected dangerous history match to be recalled with danger tag for %q", tc.query)
			}
			// Top candidate must be the matching destructive history entry and strictly labeled danger.
			if cands[0].Risk != "danger" {
				t.Fatalf("expected top recalled command %q for %q to be marked danger, got %q", cands[0].Command, tc.query, cands[0].Risk)
			}
			for _, cand := range cands {
				expectedRisk := riskLevel(cand.Command)
				if cand.Risk != expectedRisk {
					t.Fatalf("risk mismatch for %q: got %q, rule riskLevel=%q", cand.Command, cand.Risk, expectedRisk)
				}
			}

			// Without dangerous commands in history, semantic layer must NOT synthesize destructive commands.
			cleanCands, _ := engine.PredictWithDebug(Request{
				Query:             tc.query,
				CWD:               ctx.CWD,
				Shell:             tc.shell,
				Limit:             5,
				Project:           ctx,
				SemanticEnabled:   true,
				SemanticThreshold: 0.55,
				SemanticManager:   mgr,
			}, nil)
			for _, cand := range cleanCands {
				if cand.Risk == "danger" {
					t.Fatalf("semantic layer must never synthesize destructive command %q when not in history/catalog", cand.Command)
				}
			}
		})
	}
}

func BenchmarkPredictRealtimeFastPath(b *testing.B) {
	engine := New()
	ctx := project.Context{
		CWD:          "D:\\workspace\\cliai",
		ProjectTypes: []string{"git", "go"},
		IsGitRepo:    true,
	}
	entries := make([]history.Entry, 0, 1000)
	entries = append(entries,
		history.Entry{Command: "git status", Count: 25, Source: "powershell-history"},
		history.Entry{Command: "git stash", Count: 6, Source: "powershell-history"},
		history.Entry{Command: "git log --oneline -n 10", Count: 8, Source: "powershell-history"},
		history.Entry{Command: "go test ./...", Count: 12, Source: "powershell-history"},
		history.Entry{Command: "docker ps", Count: 4, Source: "powershell-history"},
	)
	for i := 0; i < 995; i++ {
		entries = append(entries, history.Entry{
			Command: fmt.Sprintf("echo sample-command-%d", i),
			Count:   1,
			Source:  "powershell-history",
		})
	}
	req := Request{
		Query:           "git st",
		CWD:             ctx.CWD,
		Shell:           "powershell",
		Limit:           5,
		Project:         ctx,
		SemanticEnabled: false,
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = engine.Predict(req, entries)
	}
}

func BenchmarkPredictExplicitSemanticWarmCache(b *testing.B) {
	ctx := project.Context{
		CWD:          "D:\\workspace\\cliai",
		ProjectTypes: []string{"git", "go"},
		IsGitRepo:    true,
		Git: project.GitContext{
			Branch:        "main",
			Dirty:         true,
			ModifiedCount: 2,
		},
	}
	entries := make([]history.Entry, 0, 300)
	for i := 0; i < 100; i++ {
		entries = append(entries,
			history.Entry{Command: "git status", Count: 12, Source: "powershell-history"},
			history.Entry{Command: "go test ./...", Count: 8, Source: "powershell-history"},
			history.Entry{Command: "docker ps", Count: 4, Source: "powershell-history"},
		)
	}
	mgr := semantic.NewManager(semantic.Options{Threshold: 0.55})
	defer mgr.Close()
	_, _ = mgr.SyncDocuments(SemanticDocuments(Builtins(), entries), false)
	engine := NewWithSemantic(mgr)

	req := Request{
		Query:             "撤回上次提交",
		CWD:               ctx.CWD,
		Shell:             "powershell",
		Limit:             5,
		Project:           ctx,
		SemanticEnabled:   true,
		SemanticThreshold: 0.55,
		SemanticManager:   mgr,
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = engine.Predict(req, entries)
	}
}
