package history

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHistoryFileStampRoundTrip(t *testing.T) {
	dir := t.TempDir()
	historyPath := filepath.Join(dir, ".zsh_history")
	if err := os.WriteFile(historyPath, []byte("git status\nls -la\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	current, ok := HistoryFileStamp(historyPath)
	if !ok {
		t.Fatal("expected a stamp for an existing history file")
	}

	stampPath := filepath.Join(dir, "history_cache.stamp.json")
	if err := SaveStamp(stampPath, current); err != nil {
		t.Fatalf("save stamp: %v", err)
	}

	saved, ok := LoadStamp(stampPath)
	if !ok {
		t.Fatal("expected the persisted stamp to load")
	}
	if saved != current {
		t.Fatalf("stamp mismatch: saved %+v, current %+v", saved, current)
	}

	// Appending to the history file must invalidate the stamp so the realtime
	// path knows it has to re-parse instead of trusting a stale cache.
	time.Sleep(10 * time.Millisecond)
	if err := os.WriteFile(historyPath, []byte("git status\nls -la\npwd\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	updated, ok := HistoryFileStamp(historyPath)
	if !ok {
		t.Fatal("expected an updated stamp")
	}
	if updated == saved {
		t.Fatal("appending to the history file must change its stamp")
	}
}

func TestLoadStampMissingFile(t *testing.T) {
	if _, ok := LoadStamp(filepath.Join(t.TempDir(), "missing.json")); ok {
		t.Fatal("missing stamp file must report false")
	}
}
