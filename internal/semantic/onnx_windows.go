//go:build windows

package semantic

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

const (
	ortAPIVersion         = 17
	ortTensorElementInt64 = 7
	ortTensorElementFloat = 1
	ortLoggingWarning     = 2
	ortMemArenaDefault    = 0
	ortMemTypeDefault     = 0
)

// ortAPIBase mirrors the initial function-pointer table of OrtApi (C ABI)
// from ONNX Runtime >= 1.17. Using fixed offsets avoids CGO completely.
type ortAPI struct {
	table []uintptr
}

func (a *ortAPI) fn(index int) uintptr {
	return a.table[index]
}

// OrtApi vtable indices (stable since ORT 1.10; verified against onnxruntime_c_api.h).
const (
	ortIdxReleaseStatus               = 1
	ortIdxGetErrorMessage             = 2
	ortIdxCreateEnv                   = 3
	ortIdxCreateSession               = 7
	ortIdxRun                         = 9
	ortIdxCreateSessionOptions        = 10
	ortIdxSetIntraOpNumThreads        = 24
	ortIdxCreateCPUInfo               = 69
	ortIdxCreateTensorWithDataAsValue = 49
	ortIdxGetTensorMutableData        = 51
	ortIdxGetTensorTypeAndShape       = 63
	ortIdxGetDimensionsCount          = 61
	ortIdxGetDimensions               = 62
	ortIdxReleaseTensorTypeAndShape   = 66
	ortIdxReleaseEnv                  = 92
	ortIdxReleaseValue                = 93
	ortIdxReleaseSession              = 95
	ortIdxReleaseSessionOptions       = 96
	ortIdxReleaseMemoryInfo           = 98
	ortIdxSessionGetInputCount        = 30
	ortIdxSessionGetOutputCount       = 31
	ortIdxSessionGetInputName         = 36
	ortIdxSessionGetOutputName        = 37
	ortIdxGetAllocatorWithDefault     = 78
	ortIdxAllocatorFree               = 74
)

type windowsONNXEmbedder struct {
	mu         sync.Mutex
	modelID    string
	dim        int
	tok        *WordPieceTokenizer
	dll        *syscall.LazyDLL
	api        *ortAPI
	env        uintptr
	session    uintptr
	sessOpts   uintptr
	memInfo    uintptr
	inputNames []string
	outputName string
}

func openPlatformONNXEmbedder(onnxPath string, tok *WordPieceTokenizer, digest string) (Embedder, error) {
	libPath := findONNXRuntimeLibrary()
	if libPath == "" {
		libPath = "onnxruntime.dll"
	}
	dll := syscall.NewLazyDLL(libPath)
	if err := dll.Load(); err != nil {
		return nil, fmt.Errorf("onnxruntime.dll not found (%w); place onnxruntime.dll beside cliai or set CLIAI_ONNXRUNTIME_PATH", err)
	}

	getAPIBase := dll.NewProc("OrtGetApiBase")
	if err := getAPIBase.Find(); err != nil {
		return nil, fmt.Errorf("OrtGetApiBase not found in %s: %w", libPath, err)
	}

	basePtr, _, _ := getAPIBase.Call()
	if basePtr == 0 {
		return nil, fmt.Errorf("OrtGetApiBase returned null")
	}
	// OrtApiBase struct: { const OrtApi* (*GetApi)(uint32_t version); ... }
	getAPIFn := readForeignUintptr(basePtr)
	apiPtr, _, _ := syscall.SyscallN(getAPIFn, uintptr(ortAPIVersion))
	if apiPtr == 0 {
		return nil, fmt.Errorf("ONNX Runtime API version %d not supported by %s", ortAPIVersion, libPath)
	}

	table := readForeignUintptrSlice(apiPtr, 128)
	api := &ortAPI{table: table}

	e := &windowsONNXEmbedder{
		modelID: "onnx-" + filepath.Base(onnxPath) + "-" + digest[:12],
		tok:     tok,
		dll:     dll,
		api:     api,
	}

	if err := e.initSession(onnxPath); err != nil {
		_ = e.Close()
		return nil, err
	}

	// Probe embedding dimension once with a tiny input to validate graph I/O.
	probe, err := e.Embed("git status")
	if err != nil {
		_ = e.Close()
		return nil, fmt.Errorf("probe onnx embedding output: %w", err)
	}
	e.dim = len(probe)
	return e, nil
}

func (e *windowsONNXEmbedder) checkStatus(status uintptr) error {
	if status == 0 {
		return nil
	}
	msgPtr, _, _ := syscall.SyscallN(e.api.fn(ortIdxGetErrorMessage), status)
	msg := cStringToGo(msgPtr)
	syscall.SyscallN(e.api.fn(ortIdxReleaseStatus), status)
	if msg == "" {
		msg = "unknown onnxruntime error"
	}
	return fmt.Errorf("onnxruntime: %s", msg)
}

func (e *windowsONNXEmbedder) initSession(onnxPath string) error {
	logName, err := syscall.BytePtrFromString("cliai")
	if err != nil {
		return err
	}
	status, _, _ := syscall.SyscallN(
		e.api.fn(ortIdxCreateEnv),
		uintptr(ortLoggingWarning),
		uintptr(unsafe.Pointer(logName)),
		uintptr(unsafe.Pointer(&e.env)),
	)
	if err := e.checkStatus(status); err != nil {
		return err
	}

	status, _, _ = syscall.SyscallN(
		e.api.fn(ortIdxCreateSessionOptions),
		uintptr(unsafe.Pointer(&e.sessOpts)),
	)
	if err := e.checkStatus(status); err != nil {
		return err
	}

	// Keep CPU thread count modest so CLI invocations remain responsive.
	status, _, _ = syscall.SyscallN(
		e.api.fn(ortIdxSetIntraOpNumThreads),
		e.sessOpts,
		uintptr(2),
	)
	if err := e.checkStatus(status); err != nil {
		return err
	}

	modelWide, err := syscall.UTF16PtrFromString(onnxPath)
	if err != nil {
		return err
	}
	status, _, _ = syscall.SyscallN(
		e.api.fn(ortIdxCreateSession),
		e.env,
		uintptr(unsafe.Pointer(modelWide)),
		e.sessOpts,
		uintptr(unsafe.Pointer(&e.session)),
	)
	if err := e.checkStatus(status); err != nil {
		return err
	}

	status, _, _ = syscall.SyscallN(
		e.api.fn(ortIdxCreateCPUInfo),
		uintptr(ortMemArenaDefault),
		uintptr(ortMemTypeDefault),
		uintptr(unsafe.Pointer(&e.memInfo)),
	)
	if err := e.checkStatus(status); err != nil {
		return err
	}

	var allocator uintptr
	status, _, _ = syscall.SyscallN(
		e.api.fn(ortIdxGetAllocatorWithDefault),
		uintptr(unsafe.Pointer(&allocator)),
	)
	if err := e.checkStatus(status); err != nil {
		return err
	}

	var inputCount uintptr
	status, _, _ = syscall.SyscallN(
		e.api.fn(ortIdxSessionGetInputCount),
		e.session,
		uintptr(unsafe.Pointer(&inputCount)),
	)
	if err := e.checkStatus(status); err != nil {
		return err
	}
	for i := uintptr(0); i < inputCount; i++ {
		var namePtr uintptr
		status, _, _ = syscall.SyscallN(
			e.api.fn(ortIdxSessionGetInputName),
			e.session,
			i,
			allocator,
			uintptr(unsafe.Pointer(&namePtr)),
		)
		if err := e.checkStatus(status); err != nil {
			return err
		}
		e.inputNames = append(e.inputNames, cStringToGo(namePtr))
		syscall.SyscallN(e.api.fn(ortIdxAllocatorFree), allocator, namePtr)
	}

	var outputCount uintptr
	status, _, _ = syscall.SyscallN(
		e.api.fn(ortIdxSessionGetOutputCount),
		e.session,
		uintptr(unsafe.Pointer(&outputCount)),
	)
	if err := e.checkStatus(status); err != nil {
		return err
	}
	if outputCount == 0 {
		return fmt.Errorf("onnx model has no outputs")
	}
	var outNamePtr uintptr
	status, _, _ = syscall.SyscallN(
		e.api.fn(ortIdxSessionGetOutputName),
		e.session,
		0,
		allocator,
		uintptr(unsafe.Pointer(&outNamePtr)),
	)
	if err := e.checkStatus(status); err != nil {
		return err
	}
	e.outputName = cStringToGo(outNamePtr)
	syscall.SyscallN(e.api.fn(ortIdxAllocatorFree), allocator, outNamePtr)
	return nil
}

func (e *windowsONNXEmbedder) ModelID() string { return e.modelID }
func (e *windowsONNXEmbedder) Backend() string { return "local-onnx-ort" }
func (e *windowsONNXEmbedder) Dim() int        { return e.dim }

func (e *windowsONNXEmbedder) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.memInfo != 0 {
		syscall.SyscallN(e.api.fn(ortIdxReleaseMemoryInfo), e.memInfo)
		e.memInfo = 0
	}
	if e.session != 0 {
		syscall.SyscallN(e.api.fn(ortIdxReleaseSession), e.session)
		e.session = 0
	}
	if e.sessOpts != 0 {
		syscall.SyscallN(e.api.fn(ortIdxReleaseSessionOptions), e.sessOpts)
		e.sessOpts = 0
	}
	if e.env != 0 {
		syscall.SyscallN(e.api.fn(ortIdxReleaseEnv), e.env)
		e.env = 0
	}
	return nil
}

func (e *windowsONNXEmbedder) Embed(text string) ([]float32, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	inputIDs, attentionMask, tokenTypeIDs := e.tok.Encode(text)
	seqLen := int64(len(inputIDs))
	shape := []int64{1, seqLen}

	var inNamePtrs []*byte
	var inValues []uintptr
	defer func() {
		for _, v := range inValues {
			if v != 0 {
				syscall.SyscallN(e.api.fn(ortIdxReleaseValue), v)
			}
		}
	}()

	for _, name := range e.inputNames {
		var data []int64
		switch strings.ToLower(name) {
		case "input_ids":
			data = inputIDs
		case "attention_mask":
			data = attentionMask
		case "token_type_ids":
			data = tokenTypeIDs
		default:
			data = attentionMask
		}
		var val uintptr
		status, _, _ := syscall.SyscallN(
			e.api.fn(ortIdxCreateTensorWithDataAsValue),
			e.memInfo,
			uintptr(unsafe.Pointer(&data[0])),
			uintptr(len(data)*8),
			uintptr(unsafe.Pointer(&shape[0])),
			uintptr(len(shape)),
			uintptr(ortTensorElementInt64),
			uintptr(unsafe.Pointer(&val)),
		)
		if err := e.checkStatus(status); err != nil {
			return nil, err
		}
		np, err := syscall.BytePtrFromString(name)
		if err != nil {
			return nil, err
		}
		inNamePtrs = append(inNamePtrs, np)
		inValues = append(inValues, val)
	}

	outNamePtr, err := syscall.BytePtrFromString(e.outputName)
	if err != nil {
		return nil, err
	}
	outNameSlice := []*byte{outNamePtr}
	var outValue uintptr

	status, _, _ := syscall.SyscallN(
		e.api.fn(ortIdxRun),
		e.session,
		0,
		uintptr(unsafe.Pointer(&inNamePtrs[0])),
		uintptr(unsafe.Pointer(&inValues[0])),
		uintptr(len(inValues)),
		uintptr(unsafe.Pointer(&outNameSlice[0])),
		1,
		uintptr(unsafe.Pointer(&outValue)),
	)
	if err := e.checkStatus(status); err != nil {
		return nil, err
	}
	defer syscall.SyscallN(e.api.fn(ortIdxReleaseValue), outValue)

	var typeInfo uintptr
	status, _, _ = syscall.SyscallN(
		e.api.fn(ortIdxGetTensorTypeAndShape),
		outValue,
		uintptr(unsafe.Pointer(&typeInfo)),
	)
	if err := e.checkStatus(status); err != nil {
		return nil, err
	}
	defer syscall.SyscallN(e.api.fn(ortIdxReleaseTensorTypeAndShape), typeInfo)

	var dimCount uintptr
	status, _, _ = syscall.SyscallN(
		e.api.fn(ortIdxGetDimensionsCount),
		typeInfo,
		uintptr(unsafe.Pointer(&dimCount)),
	)
	if err := e.checkStatus(status); err != nil {
		return nil, err
	}
	dims := make([]int64, dimCount)
	status, _, _ = syscall.SyscallN(
		e.api.fn(ortIdxGetDimensions),
		typeInfo,
		uintptr(unsafe.Pointer(&dims[0])),
		dimCount,
	)
	if err := e.checkStatus(status); err != nil {
		return nil, err
	}

	var dataPtr uintptr
	status, _, _ = syscall.SyscallN(
		e.api.fn(ortIdxGetTensorMutableData),
		outValue,
		uintptr(unsafe.Pointer(&dataPtr)),
	)
	if err := e.checkStatus(status); err != nil {
		return nil, err
	}

	// Support both [1, hidden] pooled output and [1, seq, hidden] token hidden states (CLS/mean pool).
	if len(dims) == 2 && dims[0] == 1 && dims[1] > 0 {
		hidden := int(dims[1])
		out := readForeignFloat32Slice(dataPtr, hidden)
		return normalizeL2(out), nil
	}
	if len(dims) == 3 && dims[0] == 1 && dims[1] > 0 && dims[2] > 0 {
		tokens := int(dims[1])
		hidden := int(dims[2])
		raw := readForeignFloat32Slice(dataPtr, tokens*hidden)
		// Mean pooling over active tokens (works cleanly for both BGE and E5).
		out := make([]float32, hidden)
		active := 0
		for t := 0; t < tokens && t < len(attentionMask); t++ {
			if attentionMask[t] == 0 {
				continue
			}
			base := t * hidden
			for h := 0; h < hidden; h++ {
				out[h] += raw[base+h]
			}
			active++
		}
		if active > 0 {
			inv := float32(1.0 / float64(active))
			for h := range out {
				out[h] *= inv
			}
		}
		return normalizeL2(out), nil
	}
	return nil, fmt.Errorf("unexpected onnx output tensor shape: %v", dims)
}

var (
	kernel32DLL   = syscall.NewLazyDLL("kernel32.dll")
	rtlMoveMemory = kernel32DLL.NewProc("RtlMoveMemory")
)

func copyFromForeignMemory(dst unsafe.Pointer, src uintptr, size uintptr) {
	if src == 0 || size == 0 {
		return
	}
	_, _, _ = rtlMoveMemory.Call(uintptr(dst), src, size)
}

func readForeignUintptr(addr uintptr) uintptr {
	var v uintptr
	copyFromForeignMemory(unsafe.Pointer(&v), addr, unsafe.Sizeof(v))
	return v
}

func readForeignUintptrSlice(addr uintptr, count int) []uintptr {
	out := make([]uintptr, count)
	if count > 0 {
		copyFromForeignMemory(unsafe.Pointer(&out[0]), addr, uintptr(count)*unsafe.Sizeof(uintptr(0)))
	}
	return out
}

func readForeignFloat32Slice(addr uintptr, count int) []float32 {
	out := make([]float32, count)
	if count > 0 {
		copyFromForeignMemory(unsafe.Pointer(&out[0]), addr, uintptr(count)*unsafe.Sizeof(float32(0)))
	}
	return out
}

func cStringToGo(ptr uintptr) string {
	if ptr == 0 {
		return ""
	}
	var bytes []byte
	var b byte
	for i := uintptr(0); i < 4096; i++ {
		copyFromForeignMemory(unsafe.Pointer(&b), ptr+i, 1)
		if b == 0 {
			break
		}
		bytes = append(bytes, b)
	}
	return string(bytes)
}
