package semantic

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/hailuo1122/cliai-semantic/internal/config"
)

const (
	CacheVersion = 1
	// DefaultBuiltinModelID identifies the zero-dependency offline semantic encoder.
	DefaultBuiltinModelID = "builtin-bilingual-cli-v1"
)

// Options configures lazy semantic model initialization.
type Options struct {
	ModelPath   string
	ModelSHA256 string
	CachePath   string
	Threshold   float64
}

// Embedder turns short CLI queries or candidate descriptors into L2-normalized vectors.
type Embedder interface {
	ModelID() string
	Backend() string
	Dim() int
	Embed(text string) ([]float32, error)
	Close() error
}

// Document represents a pre-existing command candidate to be embedded and indexed.
// Semantic understanding only retrieves/reranks existing Documents; it never generates new commands.
type Document struct {
	Key  string
	Text string
}

// LoadReport describes how the semantic backend was lazily initialized.
type LoadReport struct {
	Backend      string
	ModelID      string
	Dim          int
	LoadDuration time.Duration
	FallbackNote string
}

// Manager lazily initializes the local Embedder and manages persistent incremental
// embedding caches on disk.
type Manager struct {
	opts Options

	mu       sync.Mutex
	loaded   bool
	embedder Embedder
	report   LoadReport
	cache    *VectorCache
}

// NewManager creates a lazy manager without loading any model or touching disk.
func NewManager(opts Options) *Manager {
	if opts.Threshold <= 0 {
		opts.Threshold = config.DefaultSemanticThreshold
	}
	return &Manager{opts: opts}
}

// IsLoaded reports whether the semantic model has already been initialized.
func (m *Manager) IsLoaded() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.loaded
}

// EnsureLoaded lazily loads the configured local model (or falls back to the
// built-in pure-Go offline encoder) and opens the vector cache.
func (m *Manager) EnsureLoaded() (Embedder, *VectorCache, LoadReport, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.loaded && m.embedder != nil {
		return m.embedder, m.cache, m.report, nil
	}

	start := time.Now()
	embedder, fallbackNote, err := loadEmbedder(m.opts)
	if err != nil {
		return nil, nil, LoadReport{}, err
	}

	var cache *VectorCache
	if strings.TrimSpace(m.opts.CachePath) != "" {
		cache = LoadVectorCache(m.opts.CachePath, embedder.ModelID(), embedder.Dim())
	} else {
		cache = NewVectorCache(embedder.ModelID(), embedder.Dim())
	}

	m.embedder = embedder
	m.cache = cache
	m.loaded = true
	m.report = LoadReport{
		Backend:      embedder.Backend(),
		ModelID:      embedder.ModelID(),
		Dim:          embedder.Dim(),
		LoadDuration: time.Since(start),
		FallbackNote: fallbackNote,
	}
	return m.embedder, m.cache, m.report, nil
}

// Close releases any underlying runtime resources.
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.embedder != nil {
		err := m.embedder.Close()
		m.embedder = nil
		m.loaded = false
		return err
	}
	return nil
}

// EmbedQuery computes the embedding for a single query.
func (m *Manager) EmbedQuery(query string) ([]float32, LoadReport, error) {
	embedder, _, report, err := m.EnsureLoaded()
	if err != nil {
		return nil, LoadReport{}, err
	}
	vec, err := embedder.Embed(query)
	if err != nil {
		return nil, report, err
	}
	return vec, report, nil
}

// SyncDocuments incrementally embeds only new or changed documents and persists
// the updated cache if CachePath is configured.
func (m *Manager) SyncDocuments(docs []Document, persist bool) (int, error) {
	embedder, cache, _, err := m.EnsureLoaded()
	if err != nil {
		return 0, err
	}

	added := 0
	for _, doc := range docs {
		key := strings.TrimSpace(doc.Key)
		if key == "" {
			continue
		}
		textHash := shortTextHash(doc.Text)
		if _, ok := cache.Get(key, textHash); ok {
			continue
		}
		vec, err := embedder.Embed(doc.Text)
		if err != nil {
			return added, err
		}
		cache.Put(key, textHash, vec)
		added++
	}

	if persist && added > 0 && strings.TrimSpace(m.opts.CachePath) != "" {
		if err := cache.Save(m.opts.CachePath); err != nil {
			return added, err
		}
	}
	return added, nil
}

// LookupOrEmbed returns a cached vector or computes and stores it in memory.
func (m *Manager) LookupOrEmbed(doc Document) ([]float32, bool, error) {
	embedder, cache, _, err := m.EnsureLoaded()
	if err != nil {
		return nil, false, err
	}
	key := strings.TrimSpace(doc.Key)
	textHash := shortTextHash(doc.Text)
	if vec, ok := cache.Get(key, textHash); ok {
		return vec, true, nil
	}
	vec, err := embedder.Embed(doc.Text)
	if err != nil {
		return nil, false, err
	}
	cache.Put(key, textHash, vec)
	return vec, false, nil
}

// PersistCache writes any in-memory additions to disk.
func (m *Manager) PersistCache() error {
	m.mu.Lock()
	cache := m.cache
	cachePath := strings.TrimSpace(m.opts.CachePath)
	m.mu.Unlock()
	if cache == nil || cachePath == "" || !cache.Dirty() {
		return nil
	}
	return cache.Save(cachePath)
}

func loadEmbedder(opts Options) (Embedder, string, error) {
	modelPath := strings.TrimSpace(opts.ModelPath)
	if modelPath == "" {
		if defaultDir, err := config.DefaultSemanticModelDir(); err == nil {
			if resolved := discoverLocalModel(defaultDir); resolved != "" {
				modelPath = resolved
			}
		}
	}

	if modelPath != "" {
		emb, err := tryLoadLocalModel(modelPath, opts.ModelSHA256)
		if err == nil {
			return emb, "", nil
		}
		// If the user explicitly configured a SHA256 mismatch, surface it as a hard integrity error.
		if errors.Is(err, ErrIntegrityMismatch) {
			return nil, "", err
		}
		return NewBuiltinEmbedder(), fmt.Sprintf("local model unavailable (%v); using built-in offline semantic encoder", err), nil
	}

	return NewBuiltinEmbedder(), "", nil
}

// ErrIntegrityMismatch indicates a local model file failed SHA256 verification.
var ErrIntegrityMismatch = errors.New("semantic model sha256 mismatch")

// VerifyFileSHA256 computes a file's SHA256 hex digest and checks it against expected (if non-empty).
func VerifyFileSHA256(path string, expected string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	actual := hex.EncodeToString(h.Sum(nil))
	want := strings.ToLower(strings.TrimSpace(expected))
	if want != "" && actual != want {
		return actual, fmt.Errorf("%w: expected %s, got %s", ErrIntegrityMismatch, want, actual)
	}
	return actual, nil
}

func discoverLocalModel(dir string) string {
	candidates := []string{
		filepath.Join(dir, "bge-small-zh-v1.5"),
		filepath.Join(dir, "multilingual-e5-small"),
		filepath.Join(dir, "model_quantized.onnx"),
		filepath.Join(dir, "model.onnx"),
		filepath.Join(dir, "static_model.json"),
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

func tryLoadLocalModel(modelPath string, expectedSHA256 string) (Embedder, error) {
	info, err := os.Stat(modelPath)
	if err != nil {
		return nil, err
	}

	onnxPath := ""
	vocabPath := ""
	if info.IsDir() {
		for _, rel := range []string{"model_quantized.onnx", "model_int8.onnx", "model.onnx", filepath.Join("onnx", "model_quantized.onnx"), filepath.Join("onnx", "model.onnx")} {
			candidate := filepath.Join(modelPath, rel)
			if _, statErr := os.Stat(candidate); statErr == nil {
				onnxPath = candidate
				break
			}
		}
		for _, rel := range []string{"vocab.txt", filepath.Join("tokenizer", "vocab.txt")} {
			candidate := filepath.Join(modelPath, rel)
			if _, statErr := os.Stat(candidate); statErr == nil {
				vocabPath = candidate
				break
			}
		}
		if onnxPath == "" {
			staticPath := filepath.Join(modelPath, "static_model.json")
			if _, statErr := os.Stat(staticPath); statErr == nil {
				return loadStaticJSONModel(staticPath, expectedSHA256)
			}
			return nil, fmt.Errorf("no model_quantized.onnx / model.onnx / static_model.json found in %s", modelPath)
		}
	} else if strings.HasSuffix(strings.ToLower(modelPath), ".json") {
		return loadStaticJSONModel(modelPath, expectedSHA256)
	} else {
		onnxPath = modelPath
		dir := filepath.Dir(modelPath)
		for _, rel := range []string{"vocab.txt", filepath.Join("..", "vocab.txt")} {
			candidate := filepath.Join(dir, rel)
			if _, statErr := os.Stat(candidate); statErr == nil {
				vocabPath = candidate
				break
			}
		}
	}

	digest, err := VerifyFileSHA256(onnxPath, expectedSHA256)
	if err != nil {
		return nil, err
	}
	if vocabPath == "" {
		return nil, fmt.Errorf("vocab.txt not found alongside %s", onnxPath)
	}

	return newONNXEmbedder(onnxPath, vocabPath, digest)
}

// CosineSimilarity computes cosine similarity between two L2-normalized vectors.
func CosineSimilarity(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
	}
	if math.IsNaN(dot) || math.IsInf(dot, 0) {
		return 0
	}
	if dot > 1 {
		return 1
	}
	if dot < -1 {
		return -1
	}
	return dot
}

func normalizeL2(vec []float32) []float32 {
	var sum float64
	for _, v := range vec {
		sum += float64(v) * float64(v)
	}
	if sum <= 1e-12 {
		return vec
	}
	inv := float32(1.0 / math.Sqrt(sum))
	for i := range vec {
		vec[i] *= inv
	}
	return vec
}

func shortTextHash(text string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(text)))
	return hex.EncodeToString(sum[:8])
}

// VectorCache stores precomputed candidate embeddings incrementally on disk.
type VectorCache struct {
	mu      sync.RWMutex
	version int
	modelID string
	dim     int
	entries map[string]cachedVector
	dirty   bool
}

type cachedVector struct {
	TextHash string    `json:"h"`
	Vector   []float32 `json:"v"`
}

type vectorCacheFile struct {
	Version int                     `json:"version"`
	ModelID string                  `json:"model_id"`
	Dim     int                     `json:"dim"`
	Entries map[string]cachedVector `json:"entries"`
}

func NewVectorCache(modelID string, dim int) *VectorCache {
	return &VectorCache{
		version: CacheVersion,
		modelID: modelID,
		dim:     dim,
		entries: make(map[string]cachedVector),
	}
}

func LoadVectorCache(path string, modelID string, dim int) *VectorCache {
	cache := NewVectorCache(modelID, dim)
	data, err := os.ReadFile(path)
	if err != nil {
		return cache
	}
	var disk vectorCacheFile
	if err := json.Unmarshal(data, &disk); err != nil {
		return cache
	}
	if disk.Version != CacheVersion || disk.ModelID != modelID || disk.Dim != dim || disk.Entries == nil {
		return cache
	}
	for k, entry := range disk.Entries {
		if len(entry.Vector) == dim {
			cache.entries[k] = entry
		}
	}
	return cache
}

func (c *VectorCache) Get(key string, textHash string) ([]float32, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, ok := c.entries[key]
	if !ok || entry.TextHash != textHash || len(entry.Vector) != c.dim {
		return nil, false
	}
	return entry.Vector, true
}

func (c *VectorCache) Put(key string, textHash string, vec []float32) {
	if len(vec) != c.dim {
		return
	}
	copied := make([]float32, len(vec))
	copy(copied, vec)
	c.mu.Lock()
	c.entries[key] = cachedVector{
		TextHash: textHash,
		Vector:   copied,
	}
	c.dirty = true
	c.mu.Unlock()
}

func (c *VectorCache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.entries)
}

func (c *VectorCache) Dirty() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.dirty
}

func (c *VectorCache) Save(path string) error {
	c.mu.Lock()
	snapshot := vectorCacheFile{
		Version: c.version,
		ModelID: c.modelID,
		Dim:     c.dim,
		Entries: make(map[string]cachedVector, len(c.entries)),
	}
	for k, v := range c.entries {
		snapshot.Entries[k] = v
	}
	c.dirty = false
	c.mu.Unlock()

	data, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	return config.WriteFileAtomic(path, data, 0o600)
}
