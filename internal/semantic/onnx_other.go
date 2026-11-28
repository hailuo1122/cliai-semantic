//go:build !windows

package semantic

import (
	"fmt"
	"runtime"
)

func openPlatformONNXEmbedder(onnxPath string, tok *WordPieceTokenizer, digest string) (Embedder, error) {
	_ = onnxPath
	_ = tok
	_ = digest
	return nil, fmt.Errorf("zero-CGO ONNX Runtime dynamic loader is currently available on Windows or via local static JSON models on %s; using built-in offline semantic encoder", runtime.GOOS)
}
