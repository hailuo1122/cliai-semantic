package semantic

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ONNXRuntimeHints returns standard search paths for a user-installed local
// ONNX Runtime shared library (zero CGO, optional high-accuracy backend).
func ONNXRuntimeHints() []string {
	var paths []string
	if env := strings.TrimSpace(os.Getenv("CLIAI_ONNXRUNTIME_PATH")); env != "" {
		paths = append(paths, env)
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		switch runtime.GOOS {
		case "windows":
			paths = append(paths, filepath.Join(exeDir, "onnxruntime.dll"))
		case "darwin":
			paths = append(paths, filepath.Join(exeDir, "libonnxruntime.dylib"))
		default:
			paths = append(paths, filepath.Join(exeDir, "libonnxruntime.so"))
		}
	}
	switch runtime.GOOS {
	case "windows":
		paths = append(paths, "onnxruntime.dll")
	case "darwin":
		paths = append(paths, "/opt/homebrew/lib/libonnxruntime.dylib", "/usr/local/lib/libonnxruntime.dylib")
	default:
		paths = append(paths, "/usr/local/lib/libonnxruntime.so", "/usr/lib/libonnxruntime.so", "/usr/lib/x86_64-linux-gnu/libonnxruntime.so")
	}
	return paths
}

func findONNXRuntimeLibrary() string {
	for _, p := range ONNXRuntimeHints() {
		if filepath.IsAbs(p) {
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	return ""
}

func newONNXEmbedder(onnxPath string, vocabPath string, digest string) (Embedder, error) {
	tok, err := LoadWordPieceVocab(vocabPath, 128)
	if err != nil {
		return nil, fmt.Errorf("load wordpiece vocab: %w", err)
	}
	return openPlatformONNXEmbedder(onnxPath, tok, digest)
}
