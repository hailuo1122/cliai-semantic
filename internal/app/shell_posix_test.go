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
}
