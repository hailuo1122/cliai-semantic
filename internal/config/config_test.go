package config

import (
	"os"
	"testing"
)

func TestSetShellNormalizesPwsh(t *testing.T) {
	cfg := Default()
	if err := Set(cfg, "shell", "pwsh"); err != nil {
		t.Fatalf("Set returned error: %v", err)
	}
	if cfg.Shell != "powershell" {
		t.Fatalf("expected powershell, got %q", cfg.Shell)
	}
}

func TestSetShellSupportsZsh(t *testing.T) {
	cfg := Default()
	if err := Set(cfg, "shell", "zsh"); err != nil {
		t.Fatalf("Set returned error: %v", err)
	}
	if cfg.Shell != "zsh" {
		t.Fatalf("expected zsh, got %q", cfg.Shell)
	}
}

func TestSetShellRejectsUnsupportedValue(t *testing.T) {
	cfg := Default()
	if err := Set(cfg, "shell", "cmd"); err == nil {
		t.Fatalf("expected unsupported shell error")
	}
}

func TestSetShellUpdatesDefaultHistoryPath(t *testing.T) {
	cfg := &Config{
		Shell:       "powershell",
		HistoryPath: defaultHistoryPath("powershell"),
	}

	if err := Set(cfg, "shell", "zsh"); err != nil {
		t.Fatalf("Set returned error: %v", err)
	}
	if cfg.Shell != "zsh" {
		t.Fatalf("expected zsh, got %q", cfg.Shell)
	}
	if cfg.HistoryPath != defaultHistoryPath("zsh") {
		t.Fatalf("expected zsh history path %q, got %q", defaultHistoryPath("zsh"), cfg.HistoryPath)
	}
}

func TestSetShellPreservesCustomHistoryPath(t *testing.T) {
	cfg := &Config{
		Shell:       "powershell",
		HistoryPath: "/tmp/custom-history.txt",
	}

	if err := Set(cfg, "shell", "bash"); err != nil {
		t.Fatalf("Set returned error: %v", err)
	}
	if cfg.HistoryPath != "/tmp/custom-history.txt" {
		t.Fatalf("expected custom history path to be preserved, got %q", cfg.HistoryPath)
	}
}

func TestSetLocalMaxHistory(t *testing.T) {
	cfg := Default()
	if err := Set(cfg, "local.max_history", "5000"); err != nil {
		t.Fatalf("Set returned error: %v", err)
	}
	if cfg.Local.MaxHistory != 5000 {
		t.Fatalf("expected max history 5000, got %d", cfg.Local.MaxHistory)
	}
	if err := Set(cfg, "local.max_history", "-1"); err == nil {
		t.Fatalf("expected negative local.max_history to be rejected")
	}
}

func TestApplyEnvNormalizesShellAndUpdatesDefaultHistoryPath(t *testing.T) {
	t.Setenv("CLIAI_SHELL", "pwsh")
	t.Setenv("CLIAI_HISTORY_PATH", "")

	cfg := &Config{
		Shell:       "zsh",
		HistoryPath: defaultHistoryPath("zsh"),
	}
	applyEnv(cfg)
	if cfg.Shell != "powershell" {
		t.Fatalf("expected powershell, got %q", cfg.Shell)
	}
	if cfg.HistoryPath != defaultHistoryPath("powershell") {
		t.Fatalf("expected powershell history path %q, got %q", defaultHistoryPath("powershell"), cfg.HistoryPath)
	}
}

func TestSetRejectsRemovedOpenAIKeys(t *testing.T) {
	cfg := Default()
	for _, key := range []string{
		"openai.enabled",
		"openai.base_url",
		"openai.api_key",
		"openai.model",
		"openai.timeout_seconds",
	} {
		if err := Set(cfg, key, "test"); err == nil {
			t.Fatalf("expected removed key %q to be rejected", key)
		}
	}
}

func TestDefaultHistoryPathRespectsUnixEnvVars(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("ZDOTDIR", tmp)
	t.Setenv("HISTFILE", "")
	if got := DefaultHistoryPath("zsh"); got != tmp+string(os.PathSeparator)+".zsh_history" {
		t.Fatalf("expected ZDOTDIR zsh history, got %q", got)
	}

	customHist := tmp + string(os.PathSeparator) + "custom.zsh_history"
	t.Setenv("HISTFILE", customHist)
	if got := DefaultHistoryPath("zsh"); got != customHist {
		t.Fatalf("expected HISTFILE zsh history, got %q", got)
	}

	t.Setenv("XDG_DATA_HOME", tmp)
	wantFish := tmp + string(os.PathSeparator) + "fish" + string(os.PathSeparator) + "fish_history"
	if got := DefaultHistoryPath("fish"); got != wantFish {
		t.Fatalf("expected XDG_DATA_HOME fish history %q, got %q", wantFish, got)
	}
}

func TestSetSemanticConfigKeysAndEnv(t *testing.T) {
	cfg := Default()
	if !cfg.Semantic.Enabled || cfg.Semantic.RealtimeEnabled {
		t.Fatalf("unexpected semantic defaults: %+v", cfg.Semantic)
	}
	if cfg.Semantic.Threshold != DefaultSemanticThreshold {
		t.Fatalf("expected default threshold %.2f, got %.2f", DefaultSemanticThreshold, cfg.Semantic.Threshold)
	}

	if err := Set(cfg, "semantic.enabled", "false"); err != nil {
		t.Fatalf("set semantic.enabled: %v", err)
	}
	if err := Set(cfg, "semantic.realtime_enabled", "true"); err != nil {
		t.Fatalf("set semantic.realtime_enabled: %v", err)
	}
	if err := Set(cfg, "semantic.model_path", "/tmp/models/bge"); err != nil {
		t.Fatalf("set semantic.model_path: %v", err)
	}
	sha := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	if err := Set(cfg, "semantic.model_sha256", sha); err != nil {
		t.Fatalf("set semantic.model_sha256: %v", err)
	}
	if err := Set(cfg, "semantic.threshold", "0.62"); err != nil {
		t.Fatalf("set semantic.threshold: %v", err)
	}

	if cfg.Semantic.Enabled || !cfg.Semantic.RealtimeEnabled || cfg.Semantic.ModelPath != "/tmp/models/bge" || cfg.Semantic.ModelSHA256 != sha || cfg.Semantic.Threshold != 0.62 {
		t.Fatalf("unexpected semantic config after Set: %+v", cfg.Semantic)
	}

	if err := Set(cfg, "semantic.threshold", "0.99"); err == nil {
		t.Fatalf("expected out-of-range threshold error")
	}
	if err := Set(cfg, "semantic.model_sha256", "not-a-sha"); err == nil {
		t.Fatalf("expected invalid sha256 error")
	}

	t.Setenv("CLIAI_SEMANTIC_ENABLED", "true")
	t.Setenv("CLIAI_SEMANTIC_REALTIME", "false")
	t.Setenv("CLIAI_SEMANTIC_MODEL_PATH", "/opt/cliai/bge")
	t.Setenv("CLIAI_SEMANTIC_THRESHOLD", "0.58")
	applyEnv(cfg)
	if !cfg.Semantic.Enabled || cfg.Semantic.RealtimeEnabled || cfg.Semantic.ModelPath != "/opt/cliai/bge" || cfg.Semantic.Threshold != 0.58 {
		t.Fatalf("unexpected semantic config after applyEnv: %+v", cfg.Semantic)
	}
}
