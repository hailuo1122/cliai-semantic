package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/hailuo1122/cliai-semantic/internal/predict"
)

type stubPredictorQueryService struct {
	suggestions []predict.Candidate
	err         error
}

func (s stubPredictorQueryService) Query(request predictorServiceRequest) ([]predict.Candidate, error) {
	return s.suggestions, s.err
}

func TestNormalizePredictArgsSupportsLeadingAndTrailingFlags(t *testing.T) {
	got := normalizePredictArgs([]string{"--json", "安装", "vscode", "--limit", "3"})
	want := []string{"--json", "--limit", "3", "安装", "vscode"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected args\nwant: %#v\ngot:  %#v", want, got)
	}
}

func TestNormalizePredictArgsKeepsFlagLikeQueryTokensInMiddle(t *testing.T) {
	got := normalizePredictArgs([]string{"搜索", "--json", "文件"})
	want := []string{"搜索", "--json", "文件"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected args\nwant: %#v\ngot:  %#v", want, got)
	}
}

func TestNormalizePredictArgsDoesNotPanicOnFlagValueOverlap(t *testing.T) {
	got := normalizePredictArgs([]string{"--shell", "--cwd", "foo"})
	want := []string{"--shell", "--cwd", "foo"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected args\nwant: %#v\ngot:  %#v", want, got)
	}
}

func TestNormalizePredictArgsPreservesTokensAfterDoubleDash(t *testing.T) {
	got := normalizePredictArgs([]string{"--shell", "bash", "--", "docker", "ps", "--json"})
	want := []string{"--shell", "bash", "--", "docker", "ps", "--json"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected args\nwant: %#v\ngot:  %#v", want, got)
	}
}

func TestRunPredictorStreamEchoesRequestID(t *testing.T) {
	var stdout bytes.Buffer
	service := stubPredictorQueryService{
		suggestions: []predict.Candidate{{Command: "git status"}},
	}
	code := runPredictorStream(service, strings.NewReader("{\"id\":42,\"input\":\"git st\"}\n"), &stdout, &bytes.Buffer{})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}

	var response predictorServiceResponse
	if err := json.Unmarshal(stdout.Bytes(), &response); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if response.ID != 42 {
		t.Fatalf("expected echoed request id 42, got %d", response.ID)
	}
}

func TestRunVersionIncludesBuildMetadata(t *testing.T) {
	oldVersion, oldCommit, oldBuildDate := Version, Commit, BuildDate
	Version, Commit, BuildDate = "1.2.3", "abc123", "2026-05-03T10:00:00"
	defer func() {
		Version, Commit, BuildDate = oldVersion, oldCommit, oldBuildDate
	}()

	var stdout bytes.Buffer
	code := Run([]string{"version"}, &stdout, &bytes.Buffer{})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	output := stdout.String()
	if !strings.Contains(output, "1.2.3") || !strings.Contains(output, "abc123") {
		t.Fatalf("unexpected version output: %q", output)
	}
}

func TestClipboardCommandSelectsMacOSClipboardTool(t *testing.T) {
	name, args, err := clipboardCommand("darwin", func(file string) (string, error) {
		if file == "pbcopy" {
			return "/usr/bin/pbcopy", nil
		}
		return "", errors.New("not found")
	})
	if err != nil {
		t.Fatalf("clipboardCommand returned error: %v", err)
	}
	if name != "pbcopy" {
		t.Fatalf("expected pbcopy, got %q", name)
	}
	if len(args) != 0 {
		t.Fatalf("expected no args, got %#v", args)
	}
}

func TestClipboardCommandSelectsLinuxClipboardTool(t *testing.T) {
	name, args, err := clipboardCommand("linux", func(file string) (string, error) {
		if file == "xclip" {
			return "/usr/bin/xclip", nil
		}
		return "", errors.New("not found")
	})
	if err != nil {
		t.Fatalf("clipboardCommand returned error: %v", err)
	}
	if name != "xclip" {
		t.Fatalf("expected xclip, got %q", name)
	}
	wantArgs := []string{"-selection", "clipboard"}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("unexpected args\nwant: %#v\ngot:  %#v", wantArgs, args)
	}
}

func TestClipboardCommandReturnsHelpfulErrorWhenToolMissing(t *testing.T) {
	_, _, err := clipboardCommand("linux", func(file string) (string, error) {
		return "", errors.New("not found")
	})
	if err == nil {
		t.Fatalf("expected error when no clipboard tool is available")
	}
	if !strings.Contains(err.Error(), "wl-copy") {
		t.Fatalf("expected helpful install hint, got %q", err.Error())
	}
}

func TestPrintHelpUsesLocalFirstPositioning(t *testing.T) {
	var stdout bytes.Buffer
	code := Run([]string{"help"}, &stdout, &bytes.Buffer{})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}

	output := stdout.String()
	if !strings.Contains(output, "local-first command prediction and completion CLI") {
		t.Fatalf("expected local-first help text, got %q", output)
	}
	if !strings.Contains(output, "history import           Import shell history into the local cache") {
		t.Fatalf("expected cross-shell history help text, got %q", output)
	}
	if strings.Contains(output, "--no-cloud") {
		t.Fatalf("did not expect removed --no-cloud flag in help output: %q", output)
	}
	if !strings.Contains(output, "shell init <shell>") || !strings.Contains(output, "powershell, bash, zsh, or fish") {
		t.Fatalf("expected shell help text for powershell, bash, zsh, and fish, got %q", output)
	}
	if !strings.Contains(output, "shell install powershell-helpers") {
		t.Fatalf("expected explicit powershell helper install help text, got %q", output)
	}
}

func TestRunPredictorUsageDoesNotMentionRemovedNoCloudFlag(t *testing.T) {
	var stderr bytes.Buffer
	code := runPredictor([]string{}, &bytes.Buffer{}, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}

	output := stderr.String()
	if !strings.Contains(output, "usage: cliai predictor serve [--limit 8] [--shell powershell]") {
		t.Fatalf("unexpected usage output: %q", output)
	}
	if strings.Contains(output, "--no-cloud") {
		t.Fatalf("did not expect removed --no-cloud flag in predictor usage: %q", output)
	}
}

func TestRunShellInitPowerShellHelpersPrintsAliasSnippet(t *testing.T) {
	var stdout bytes.Buffer
	code := runShell([]string{"init", "powershell-helpers"}, &stdout, &bytes.Buffer{})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}

	output := stdout.String()
	if !strings.Contains(output, "Set-Alias -Name csg") || !strings.Contains(output, "Set-Alias -Name csi") || !strings.Contains(output, "Set-Alias -Name csc") {
		t.Fatalf("expected helper aliases in snippet, got %q", output)
	}
	if !strings.Contains(output, "Get-CliaiExecutable") || !strings.Contains(output, "--cwd $PWD.Path") {
		t.Fatalf("expected safer helper snippet with cwd-aware execution, got %q", output)
	}
	if strings.Contains(output, "Write-Host \"cliai helper loaded") {
		t.Fatalf("did not expect noisy profile Write-Host in snippet, got %q", output)
	}
}

func TestRunPredictorStreamReturnsJSONErrorForInvalidRequest(t *testing.T) {
	var stdout bytes.Buffer
	code := runPredictorStream(stubPredictorQueryService{}, strings.NewReader("{broken-json\n"), &stdout, &bytes.Buffer{})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}

	var response predictorServiceResponse
	if err := json.Unmarshal(stdout.Bytes(), &response); err != nil {
		t.Fatalf("expected JSON response, got error: %v, raw=%q", err, stdout.String())
	}
	if !strings.Contains(response.Error, "decode request") {
		t.Fatalf("expected decode error response, got %#v", response)
	}
}

func TestPrintDebugIncludesRejectedCandidates(t *testing.T) {
	var stderr bytes.Buffer
	printDebug(&stderr, debugInfo{
		Query:          "git st",
		Shell:          "powershell",
		CWD:            "D:\\sanqiu\\cliai",
		HistoryEntries: 10,
		FeedbackCount:  2,
	}, []predict.Candidate{
		{
			Command: "git status",
			Source:  "history",
			Score:   120,
			Risk:    "safe",
			Reason:  "history hit; matched test intent",
			Details: []string{"matches git st prefix"},
		},
	}, predict.DebugReport{
		Rejected: []predict.RejectedCandidate{
			{
				Command: "git clone https://example.com/repo.git",
				Source:  "history",
				Score:   12,
				Reason:  "rejected by gate: subcommand mismatch for explicit command prefix",
			},
		},
	})

	output := stderr.String()
	if !strings.Contains(output, "debug candidate[0]") || !strings.Contains(output, "details=") {
		t.Fatalf("expected debug output to include candidate details, got %q", output)
	}
	if !strings.Contains(output, "debug rejected[0]") || !strings.Contains(output, "subcommand mismatch") {
		t.Fatalf("expected debug output to include rejected candidate reason, got %q", output)
	}
}

func TestPrintDebugTruncatesRejectedCandidates(t *testing.T) {
	var rejected []predict.RejectedCandidate
	for i := 0; i < maxDebugRejectedCandidates+3; i++ {
		rejected = append(rejected, predict.RejectedCandidate{
			Command: "cmd",
			Source:  "history",
			Reason:  "rejected by gate",
		})
	}

	var stderr bytes.Buffer
	printDebug(&stderr, debugInfo{}, nil, predict.DebugReport{Rejected: rejected})
	output := stderr.String()
	if !strings.Contains(output, "debug rejected_truncated=3") {
		t.Fatalf("expected truncated rejected summary, got %q", output)
	}
}

func TestPredictRealtimeFastPathDisablesSemanticByDefault(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("APPDATA", tmp)
	t.Setenv("LOCALAPPDATA", tmp)
	t.Setenv("XDG_CONFIG_HOME", tmp)

	var stdout, stderr bytes.Buffer
	// Realtime hook (--command-only) must keep semantic disabled by default.
	code := Run([]string{"predict", "--debug", "--command-only", "--cwd", tmp, "--", "看看改了啥"}, &stdout, &stderr)
	_ = code
	if !strings.Contains(stderr.String(), "debug semantic enabled=false triggered=false") {
		t.Fatalf("expected semantic disabled on --command-only fast path, got stderr=%q", stderr.String())
	}

	// Explicit predict enables local semantic fallback and resolves colloquial Chinese.
	stdout.Reset()
	stderr.Reset()
	code = Run([]string{"predict", "--debug", "--json", "--cwd", tmp, "--", "撤回上次提交"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0 on explicit semantic predict, got %d stderr=%q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "debug semantic enabled=true triggered=true") {
		t.Fatalf("expected semantic enabled & triggered on explicit predict, got stderr=%q", stderr.String())
	}
	if !strings.Contains(stdout.String(), "git reset --soft HEAD~1") {
		t.Fatalf("expected git reset --soft HEAD~1 in output, got %q", stdout.String())
	}
}

func TestSelftestDoesNotEagerlyLoadSemanticModel(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("APPDATA", tmp)
	t.Setenv("LOCALAPPDATA", tmp)
	t.Setenv("XDG_CONFIG_HOME", tmp)

	var stdout, stderr bytes.Buffer
	code := Run([]string{"selftest", "--json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected selftest exit 0, got %d stderr=%q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"lazy_loaded": false`) {
		t.Fatalf("expected selftest to keep lazy_loaded=false, got %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), `"package_manager":`) {
		t.Fatalf("expected selftest to include package_manager, got %q", stdout.String())
	}
}

func TestPredictSemanticFlagEnablesSemanticWithCommandOnly(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("APPDATA", tmp)
	t.Setenv("LOCALAPPDATA", tmp)
	t.Setenv("XDG_CONFIG_HOME", tmp)

	var stdout, stderr bytes.Buffer
	code := Run([]string{"predict", "--debug", "--semantic", "--command-only", "--shell", "zsh", "--cwd", tmp, "--", "撤回上次提交"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0 on --semantic --command-only, got %d stderr=%q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "debug semantic enabled=true triggered=true") {
		t.Fatalf("expected semantic enabled & triggered with --semantic, got stderr=%q", stderr.String())
	}
	if strings.TrimSpace(stdout.String()) != "git reset --soft HEAD~1" {
		t.Fatalf("expected git reset --soft HEAD~1, got %q", stdout.String())
	}
}

func TestRunHistoryImportRespectsShellFlag(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("APPDATA", tmp)
	t.Setenv("LOCALAPPDATA", tmp)
	t.Setenv("XDG_CONFIG_HOME", tmp)

	histPath := filepath.Join(tmp, "fish_history")
	if err := os.WriteFile(histPath, []byte("- cmd: brew services list\n  when: 1715000100\n"), 0o644); err != nil {
		t.Fatalf("write fish history: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := Run([]string{"history", "import", "--shell", "fish", "--file", histPath}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d stderr=%q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "imported 1 commands") {
		t.Fatalf("expected 1 imported fish command, got %q", stdout.String())
	}
}

func TestClipboardCommandRespectsWaylandX11AndWSL2(t *testing.T) {
	t.Run("wayland_prefers_wl_copy", func(t *testing.T) {
		t.Setenv("WAYLAND_DISPLAY", "wayland-0")
		t.Setenv("DISPLAY", ":0")
		t.Setenv("WSL_DISTRO_NAME", "")
		t.Setenv("WSL_INTEROP", "")
		name, _, err := clipboardCommand("linux", func(file string) (string, error) {
			return "/usr/bin/" + file, nil
		})
		if err != nil || name != "wl-copy" {
			t.Fatalf("expected wl-copy on Wayland, got name=%q err=%v", name, err)
		}
	})

	t.Run("x11_prefers_xclip", func(t *testing.T) {
		t.Setenv("WAYLAND_DISPLAY", "")
		t.Setenv("DISPLAY", ":0")
		t.Setenv("WSL_DISTRO_NAME", "")
		t.Setenv("WSL_INTEROP", "")
		name, _, err := clipboardCommand("linux", func(file string) (string, error) {
			return "/usr/bin/" + file, nil
		})
		if err != nil || name != "xclip" {
			t.Fatalf("expected xclip on X11, got name=%q err=%v", name, err)
		}
	})

	t.Run("wsl2_falls_back_to_clip_exe", func(t *testing.T) {
		t.Setenv("WAYLAND_DISPLAY", "")
		t.Setenv("DISPLAY", "")
		t.Setenv("WSL_DISTRO_NAME", "Ubuntu")
		name, _, err := clipboardCommand("linux", func(file string) (string, error) {
			if file == "clip.exe" {
				return "/mnt/c/Windows/System32/clip.exe", nil
			}
			return "", errors.New("not found")
		})
		if err != nil || name != "clip.exe" {
			t.Fatalf("expected clip.exe fallback on WSL2, got name=%q err=%v", name, err)
		}
	})
}
