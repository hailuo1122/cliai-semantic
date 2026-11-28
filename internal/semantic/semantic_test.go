package semantic

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestBuiltinEmbedderAlignsBilingualSynonymsAndTypos(t *testing.T) {
	emb := NewBuiltinEmbedder()

	pairs := []struct {
		query string
		good  string
		bad   string
	}{
		{
			query: "看看改了啥",
			good:  "git diff Show unstaged changes git diff 改动 改了啥 变更",
			bad:   "docker ps List running containers docker container 容器",
		},
		{
			query: "撤回上次提交",
			good:  "git reset --soft HEAD~1 Undo last commit while keeping changes 撤回 撤销 回滚 上次提交",
			bad:   "go build ./... Build Go packages 编译 打包",
		},
		{
			query: "跑一下单测",
			good:  "go test ./... Run Go tests 单元测试 单测 测试",
			bad:   "git pull Pull latest changes 拉取 远程最新代码",
		},
		{
			query: "check disk usage",
			good:  "df -h Show disk space usage 磁盘 空间 disk usage",
			bad:   "git checkout -b Create and switch to a branch 新分支",
		},
		{
			query: "doker ps",
			good:  "docker ps List running containers docker container 容器",
			bad:   "git status Show git working tree status 仓库状态",
		},
	}

	for _, tc := range pairs {
		qVec, err := emb.Embed(tc.query)
		if err != nil {
			t.Fatalf("Embed(%q): %v", tc.query, err)
		}
		goodVec, err := emb.Embed(tc.good)
		if err != nil {
			t.Fatalf("Embed(%q): %v", tc.good, err)
		}
		badVec, err := emb.Embed(tc.bad)
		if err != nil {
			t.Fatalf("Embed(%q): %v", tc.bad, err)
		}
		goodSim := CosineSimilarity(qVec, goodVec)
		badSim := CosineSimilarity(qVec, badVec)
		if goodSim < 0.55 {
			t.Fatalf("expected similarity >= 0.55 for (%q, %q), got %.3f", tc.query, tc.good, goodSim)
		}
		if goodSim <= badSim+0.25 {
			t.Fatalf("expected goodSim %.3f >> badSim %.3f for query %q", goodSim, badSim, tc.query)
		}
	}
}

func TestManagerLazyLoadAndIncrementalCache(t *testing.T) {
	dir := t.TempDir()
	cachePath := filepath.Join(dir, "semantic_cache.json")

	mgr := NewManager(Options{CachePath: cachePath})
	if mgr.IsLoaded() {
		t.Fatalf("expected manager to stay unloaded until first semantic call")
	}

	docs := []Document{
		{Key: "git status", Text: "git status Show git working tree status"},
		{Key: "go test ./...", Text: "go test ./... Run Go tests"},
	}
	added, err := mgr.SyncDocuments(docs, true)
	if err != nil {
		t.Fatalf("SyncDocuments: %v", err)
	}
	if added != 2 {
		t.Fatalf("expected 2 added docs, got %d", added)
	}
	if !mgr.IsLoaded() {
		t.Fatalf("expected manager to be loaded after SyncDocuments")
	}

	// Re-open from disk and ensure existing docs are reused without recomputing.
	mgr2 := NewManager(Options{CachePath: cachePath})
	added2, err := mgr2.SyncDocuments(append(docs, Document{Key: "git diff", Text: "git diff Show changes"}), true)
	if err != nil {
		t.Fatalf("second SyncDocuments: %v", err)
	}
	if added2 != 1 {
		t.Fatalf("expected only 1 incremental addition, got %d", added2)
	}
}

func TestStaticJSONModelAndSHA256Verification(t *testing.T) {
	dir := t.TempDir()
	modelPath := filepath.Join(dir, "static_model.json")
	content := []byte(`{"model_id":"tiny-test","dim":4,"vectors":{"git":[1,0,0,0],"status":[0,1,0,0],"提交":[1,1,0,0]}}`)
	if err := os.WriteFile(modelPath, content, 0o600); err != nil {
		t.Fatalf("write model: %v", err)
	}
	sum := sha256.Sum256(content)
	goodSHA := hex.EncodeToString(sum[:])

	mgr := NewManager(Options{ModelPath: modelPath, ModelSHA256: goodSHA})
	vec, report, err := mgr.EmbedQuery("git status")
	if err != nil {
		t.Fatalf("EmbedQuery with valid sha: %v", err)
	}
	if report.Backend != "local-static-json" || len(vec) != 4 {
		t.Fatalf("unexpected static model report=%+v len=%d", report, len(vec))
	}

	badMgr := NewManager(Options{ModelPath: modelPath, ModelSHA256: "0000000000000000000000000000000000000000000000000000000000000000"})
	if _, _, err := badMgr.EmbedQuery("git status"); !errors.Is(err, ErrIntegrityMismatch) {
		t.Fatalf("expected ErrIntegrityMismatch, got %v", err)
	}
}

func TestWordPieceTokenizerHandlesChineseAndEnglish(t *testing.T) {
	dir := t.TempDir()
	vocabPath := filepath.Join(dir, "vocab.txt")
	vocab := "[PAD]\n[UNK]\n[CLS]\n[SEP]\ngit\nstat\n##us\n提\n交\n"
	if err := os.WriteFile(vocabPath, []byte(vocab), 0o600); err != nil {
		t.Fatalf("write vocab: %v", err)
	}
	tok, err := LoadWordPieceVocab(vocabPath, 32)
	if err != nil {
		t.Fatalf("LoadWordPieceVocab: %v", err)
	}
	ids, mask, _ := tok.Encode("git status 提交")
	// Expected: [CLS]=2, git=4, stat=5, ##us=6, 提=7, 交=8, [SEP]=3
	want := []int64{2, 4, 5, 6, 7, 8, 3}
	if len(ids) != len(want) || len(mask) != len(want) {
		t.Fatalf("unexpected token length: ids=%v want=%v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] || mask[i] != 1 {
			t.Fatalf("token[%d]: got id=%d mask=%d, want id=%d", i, ids[i], mask[i], want[i])
		}
	}
}
