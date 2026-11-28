package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShellInitSnippetSupportsBashAndZsh(t *testing.T) {
	bash, err := shellInitSnippet("bash")
	if err != nil {
		t.Fatalf("shellInitSnippet(bash) returned error: %v", err)
	}
	if !strings.Contains(bash, `cliai predict --shell bash --command-only`) {
		t.Fatalf("bash snippet missing command-only predictor call")
	}

	zsh, err := shellInitSnippet("zsh")
	if err != nil {
		t.Fatalf("shellInitSnippet(zsh) returned error: %v", err)
	}
	if !strings.Contains(zsh, `region_highlight=`) {
		t.Fatalf("zsh snippet missing region_highlight integration")
	}
}

func TestShellIntegrationBlockUsesShellSpecificMarkers(t *testing.T) {
	bashBlock := shellIntegrationBlock("bash", "echo bash")
	if !strings.Contains(bashBlock, bashIntegrationMarker) {
		t.Fatalf("bash block missing bash marker")
	}

	zshBlock := shellIntegrationBlock("zsh", "echo zsh")
	if !strings.Contains(zshBlock, zshIntegrationMarker) {
		t.Fatalf("zsh block missing zsh marker")
	}
	if !strings.Contains(zshBlock, integrationEndMarker) {
		t.Fatalf("zsh block missing end marker")
	}
}

func TestUpsertShellIntegrationHandlesEarlierEndMarker(t *testing.T) {
	profilePath := filepath.Join(t.TempDir(), ".zshrc")
	initial := "# custom\n" + integrationEndMarker + "\n" + shellIntegrationBlock("zsh", "echo old")
	if err := os.WriteFile(profilePath, []byte(initial), 0o644); err != nil {
		t.Fatalf("write initial profile: %v", err)
	}

	if err := upsertShellIntegration(profilePath, shellIntegrationBlock("zsh", "echo new")); err != nil {
		t.Fatalf("upsertShellIntegration returned error: %v", err)
	}

	data, err := os.ReadFile(profilePath)
	if err != nil {
		t.Fatalf("read profile: %v", err)
	}
	content := string(data)
	if strings.Count(content, zshIntegrationMarker) != 1 {
		t.Fatalf("expected single zsh marker, got %q", content)
	}
	if !strings.Contains(content, "echo new") || strings.Contains(content, "echo old") {
		t.Fatalf("expected updated block content, got %q", content)
	}
}

func TestShellInitSnippetsQuoteSuffixStrippingAndPreserveZshHighlights(t *testing.T) {
	bash, err := shellInitSnippet("bash")
	if err != nil {
		t.Fatalf("shellInitSnippet(bash): %v", err)
	}
	if !strings.Contains(bash, `suffix="${suggestion#"${buffer}"}"`) {
		t.Fatalf("bash snippet should quote buffer when stripping prefix")
	}
	if !strings.Contains(bash, `__cliai_bash_semantic_replace`) || !strings.Contains(bash, `\C-g`) {
		t.Fatalf("bash snippet missing Ctrl+G semantic replace binding")
	}

	zsh, err := shellInitSnippet("zsh")
	if err != nil {
		t.Fatalf("shellInitSnippet(zsh): %v", err)
	}
	if !strings.Contains(zsh, `suffix="${suggestion#"$BUFFER"}"`) {
		t.Fatalf("zsh snippet should quote BUFFER when stripping prefix")
	}
	if strings.Contains(zsh, "region_highlight=()") {
		t.Fatalf("zsh snippet should not wipe all region_highlight entries")
	}
	if !strings.Contains(zsh, `__cliai_zsh_semantic_replace`) || !strings.Contains(zsh, `bindkey '^G' __cliai_zsh_semantic_replace`) {
		t.Fatalf("zsh snippet missing Ctrl+G semantic replace binding")
	}
	if !strings.Contains(zsh, `bindkey '^[OC' __cliai_zsh_accept`) {
		t.Fatalf("zsh snippet missing application-mode right-arrow binding for tmux/iTerm2")
	}
}

func TestBashProfilePathOnMacOSAndLinux(t *testing.T) {
	home := t.TempDir()
	if got := bashProfilePathForOS(home, "linux"); got != filepath.Join(home, ".bashrc") {
		t.Fatalf("expected .bashrc on linux, got %q", got)
	}
	// On macOS with neither file present, default to ~/.bash_profile (login shells).
	if got := bashProfilePathForOS(home, "darwin"); got != filepath.Join(home, ".bash_profile") {
		t.Fatalf("expected .bash_profile on darwin when neither exists, got %q", got)
	}
	// If only ~/.bashrc exists on macOS, respect ~/.bashrc.
	if err := os.WriteFile(filepath.Join(home, ".bashrc"), []byte("# existing\n"), 0o644); err != nil {
		t.Fatalf("write .bashrc: %v", err)
	}
	if got := bashProfilePathForOS(home, "darwin"); got != filepath.Join(home, ".bashrc") {
		t.Fatalf("expected .bashrc on darwin when only .bashrc exists, got %q", got)
	}
	// If ~/.bash_profile also exists, prefer ~/.bash_profile.
	if err := os.WriteFile(filepath.Join(home, ".bash_profile"), []byte("# login\n"), 0o644); err != nil {
		t.Fatalf("write .bash_profile: %v", err)
	}
	if got := bashProfilePathForOS(home, "darwin"); got != filepath.Join(home, ".bash_profile") {
		t.Fatalf("expected .bash_profile on darwin when present, got %q", got)
	}
}

func TestShellInitSnippetAndProfileSupportFishAndZdotdir(t *testing.T) {
	fish, err := shellInitSnippet("fish")
	if err != nil {
		t.Fatalf("shellInitSnippet(fish): %v", err)
	}
	if !strings.Contains(fish, `__cliai_fish_semantic_replace`) || !strings.Contains(fish, `function csg`) {
		t.Fatalf("fish snippet missing helpers or semantic replace: %q", fish)
	}

	fishBlock := shellIntegrationBlock("fish", "echo fish")
	if !strings.Contains(fishBlock, fishIntegrationMarker) {
		t.Fatalf("fish block missing fish marker")
	}

	customZdot := filepath.Join(t.TempDir(), "zshcfg")
	t.Setenv("ZDOTDIR", customZdot)
	zshProfile, err := shellProfilePath("zsh")
	if err != nil {
		t.Fatalf("shellProfilePath(zsh): %v", err)
	}
	if zshProfile != filepath.Join(customZdot, ".zshrc") {
		t.Fatalf("expected ZDOTDIR .zshrc, got %q", zshProfile)
	}

	customXDG := filepath.Join(t.TempDir(), "xdg")
	t.Setenv("XDG_CONFIG_HOME", customXDG)
	fishProfile, err := shellProfilePath("fish")
	if err != nil {
		t.Fatalf("shellProfilePath(fish): %v", err)
	}
	if fishProfile != filepath.Join(customXDG, "fish", "conf.d", "cliai.fish") {
		t.Fatalf("expected XDG fish conf.d path, got %q", fishProfile)
	}
}
