package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

type Config struct {
	Shell       string         `json:"shell"`
	HistoryPath string         `json:"history_path"`
	Local       LocalConfig    `json:"local"`
	Semantic    SemanticConfig `json:"semantic"`
}

type LocalConfig struct {
	MaxHistory int `json:"max_history"`
}

type SemanticConfig struct {
	Enabled         bool    `json:"enabled"`
	RealtimeEnabled bool    `json:"realtime_enabled"`
	ModelPath       string  `json:"model_path"`
	ModelSHA256     string  `json:"model_sha256,omitempty"`
	Threshold       float64 `json:"threshold"`
}

const (
	DefaultSemanticThreshold = 0.55
	MinSemanticThreshold     = 0.20
	MaxSemanticThreshold     = 0.95
)

func defaultShell() string {
	if v := strings.ToLower(strings.TrimSpace(os.Getenv("CLIAI_SHELL"))); v != "" {
		switch v {
		case "powershell", "pwsh":
			return "powershell"
		case "bash", "zsh", "fish":
			return v
		}
	}

	switch runtime.GOOS {
	case "windows":
		return "powershell"
	default:
		if shell := filepath.Base(strings.TrimSpace(os.Getenv("SHELL"))); shell != "" {
			switch shell {
			case "pwsh":
				return "powershell"
			case "bash", "zsh", "fish":
				return shell
			}
		}
		if runtime.GOOS == "darwin" {
			return "zsh"
		}
		return "bash"
	}
}

func DefaultHistoryPath(shell string) string {
	return defaultHistoryPath(shell)
}

func defaultHistoryPath(shell string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	switch shell {
	case "powershell":
		if runtime.GOOS == "windows" {
			return filepath.Join(home, "AppData", "Roaming", "Microsoft", "Windows", "PowerShell", "PSReadLine", "ConsoleHost_history.txt")
		}
		return filepath.Join(home, ".local", "share", "powershell", "PSReadLine", "ConsoleHost_history.txt")
	case "zsh":
		if v := expandUserPath(strings.TrimSpace(os.Getenv("HISTFILE"))); v != "" {
			return v
		}
		if zdotdir := expandUserPath(strings.TrimSpace(os.Getenv("ZDOTDIR"))); zdotdir != "" {
			return filepath.Join(zdotdir, ".zsh_history")
		}
		return filepath.Join(home, ".zsh_history")
	case "fish":
		if xdgData := expandUserPath(strings.TrimSpace(os.Getenv("XDG_DATA_HOME"))); xdgData != "" {
			return filepath.Join(xdgData, "fish", "fish_history")
		}
		return filepath.Join(home, ".local", "share", "fish", "fish_history")
	case "bash":
		fallthrough
	default:
		if v := expandUserPath(strings.TrimSpace(os.Getenv("HISTFILE"))); v != "" && strings.Contains(strings.ToLower(filepath.Base(v)), "bash") {
			return v
		}
		return filepath.Join(home, ".bash_history")
	}
}

func expandUserPath(path string) string {
	if path == "" {
		return ""
	}
	if path == "~" {
		if home, err := os.UserHomeDir(); err == nil {
			return home
		}
		return path
	}
	if strings.HasPrefix(path, "~/") || strings.HasPrefix(path, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, path[2:])
		}
	}
	return path
}

func Default() *Config {
	shell := defaultShell()
	return &Config{
		Shell:       shell,
		HistoryPath: defaultHistoryPath(shell),
		Local: LocalConfig{
			MaxHistory: 4000,
		},
		Semantic: SemanticConfig{
			Enabled:         true,
			RealtimeEnabled: false,
			ModelPath:       "",
			ModelSHA256:     "",
			Threshold:       DefaultSemanticThreshold,
		},
	}
}

func configDir() (string, error) {
	if xdg := expandUserPath(strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME"))); xdg != "" {
		return filepath.Join(xdg, "cliai"), nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "cliai"), nil
}

func ConfigPath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

func HistoryCachePath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "history_cache.json"), nil
}

// HistoryStampPath stores the size/mtime of the shell history file that the
// cache was last built from. It lets the realtime path skip re-parsing a
// multi-megabyte history file on every keystroke.
func HistoryStampPath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "history_cache.stamp.json"), nil
}

func FeedbackPath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "feedback.json"), nil
}

func SemanticCachePath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "semantic_cache.json"), nil
}

func DefaultSemanticModelDir() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "models"), nil
}

func ensureDir() error {
	dir, err := configDir()
	if err != nil {
		return err
	}
	return os.MkdirAll(dir, 0o700)
}

func Load() (*Config, error) {
	cfg := Default()
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			applyEnv(cfg)
			return cfg, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if cfg.Semantic.Threshold <= 0 {
		cfg.Semantic.Threshold = DefaultSemanticThreshold
	}
	applyEnv(cfg)
	return cfg, nil
}

func Save(cfg *Config) error {
	if err := ensureDir(); err != nil {
		return err
	}
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return WriteFileAtomic(path, data, 0o600)
}

func WriteFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func applyEnv(cfg *Config) {
	if v := strings.TrimSpace(os.Getenv("CLIAI_SHELL")); v != "" {
		oldShell := cfg.Shell
		oldDefaultHistoryPath := defaultHistoryPath(oldShell)
		normalized := normalizeConfigShell(v)
		if normalized != "" {
			cfg.Shell = normalized
			if strings.TrimSpace(cfg.HistoryPath) == "" || cfg.HistoryPath == oldDefaultHistoryPath {
				cfg.HistoryPath = defaultHistoryPath(cfg.Shell)
			}
		}
	}
	if v := strings.TrimSpace(os.Getenv("CLIAI_HISTORY_PATH")); v != "" {
		cfg.HistoryPath = v
	}
	if v := strings.TrimSpace(os.Getenv("CLIAI_SEMANTIC_ENABLED")); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.Semantic.Enabled = b
		}
	}
	if v := strings.TrimSpace(os.Getenv("CLIAI_SEMANTIC_REALTIME")); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.Semantic.RealtimeEnabled = b
		}
	}
	if v := strings.TrimSpace(os.Getenv("CLIAI_SEMANTIC_MODEL_PATH")); v != "" {
		cfg.Semantic.ModelPath = v
	}
	if v := strings.TrimSpace(os.Getenv("CLIAI_SEMANTIC_MODEL_SHA256")); v != "" {
		cfg.Semantic.ModelSHA256 = strings.ToLower(v)
	}
	if v := strings.TrimSpace(os.Getenv("CLIAI_SEMANTIC_THRESHOLD")); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f >= MinSemanticThreshold && f <= MaxSemanticThreshold {
			cfg.Semantic.Threshold = f
		}
	}
}

func normalizeConfigShell(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "powershell", "pwsh":
		return "powershell"
	case "bash", "zsh", "fish":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return ""
	}
}

func Set(cfg *Config, key string, value string) error {
	switch strings.ToLower(key) {
	case "shell":
		oldShell := cfg.Shell
		oldDefaultHistoryPath := defaultHistoryPath(oldShell)
		normalized := normalizeConfigShell(value)
		if normalized == "" {
			return fmt.Errorf("unsupported shell: %s (supported: powershell, bash, zsh, fish)", value)
		}
		cfg.Shell = normalized
		if strings.TrimSpace(cfg.HistoryPath) == "" || cfg.HistoryPath == oldDefaultHistoryPath {
			cfg.HistoryPath = defaultHistoryPath(cfg.Shell)
		}
	case "history_path":
		cfg.HistoryPath = value
	case "local.max_history":
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil || n < 0 {
			return fmt.Errorf("local.max_history must be a non-negative integer")
		}
		cfg.Local.MaxHistory = n
	case "semantic.enabled":
		b, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("semantic.enabled must be true or false")
		}
		cfg.Semantic.Enabled = b
	case "semantic.realtime_enabled":
		b, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("semantic.realtime_enabled must be true or false")
		}
		cfg.Semantic.RealtimeEnabled = b
	case "semantic.model_path":
		cfg.Semantic.ModelPath = strings.TrimSpace(value)
	case "semantic.model_sha256":
		cleaned := strings.ToLower(strings.TrimSpace(value))
		if cleaned != "" && !isValidSHA256Hex(cleaned) {
			return fmt.Errorf("semantic.model_sha256 must be empty or a 64-character hex string")
		}
		cfg.Semantic.ModelSHA256 = cleaned
	case "semantic.threshold":
		f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil || f < MinSemanticThreshold || f > MaxSemanticThreshold {
			return fmt.Errorf("semantic.threshold must be between %.2f and %.2f", MinSemanticThreshold, MaxSemanticThreshold)
		}
		cfg.Semantic.Threshold = f
	default:
		return fmt.Errorf("unsupported config key: %s", key)
	}
	return nil
}

func isValidSHA256Hex(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}
