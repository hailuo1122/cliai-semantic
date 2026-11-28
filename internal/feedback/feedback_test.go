package feedback

import (
	"path/filepath"
	"testing"
)

func TestRecordAndBonus(t *testing.T) {
	path := filepath.Join(t.TempDir(), "feedback.json")
	if err := Record(path, "安装 vscode", "winget install vscode"); err != nil {
		t.Fatalf("Record returned error: %v", err)
	}
	if err := Record(path, "安装 vscode", "winget install vscode"); err != nil {
		t.Fatalf("Record returned error: %v", err)
	}

	entries, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(entries) != 1 || entries[0].Count != 2 {
		t.Fatalf("unexpected entries: %#v", entries)
	}

	bonuses := CommandBonuses("安装 vscode", entries)
	if bonuses["winget install vscode"] <= 0 {
		t.Fatalf("expected positive bonus, got %#v", bonuses)
	}

	unrelated := CommandBonuses("docker ps", entries)
	if len(unrelated) != 0 {
		t.Fatalf("expected no bonus for unrelated query, got %#v", unrelated)
	}
}

func TestRecordResortsEntriesOnCountUpdate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "feedback.json")
	if err := Record(path, "q1", "cmd1"); err != nil {
		t.Fatalf("Record q1: %v", err)
	}
	if err := Record(path, "q1", "cmd1"); err != nil {
		t.Fatalf("Record q1 again: %v", err)
	}
	if err := Record(path, "q2", "cmd2"); err != nil {
		t.Fatalf("Record q2: %v", err)
	}
	if err := Record(path, "q2", "cmd2"); err != nil {
		t.Fatalf("Record q2 second: %v", err)
	}
	if err := Record(path, "q2", "cmd2"); err != nil {
		t.Fatalf("Record q2 third: %v", err)
	}

	entries, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(entries) != 2 || entries[0].Command != "cmd2" || entries[0].Count != 3 {
		t.Fatalf("expected cmd2 sorted first with count 3, got %#v", entries)
	}
}
