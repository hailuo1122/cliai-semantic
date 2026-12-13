package app

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/hailuo1122/cliai-semantic/internal/config"
	"github.com/hailuo1122/cliai-semantic/internal/feedback"
	"github.com/hailuo1122/cliai-semantic/internal/history"
	"github.com/hailuo1122/cliai-semantic/internal/predict"
	"github.com/hailuo1122/cliai-semantic/internal/project"
	"github.com/hailuo1122/cliai-semantic/internal/semantic"
)

func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) == 0 {
		printHelp(stdout)
		return 0
	}

	switch args[0] {
	case "predict":
		return runPredict(args[1:], stdout, stderr)
	case "predictor":
		return runPredictor(args[1:], stdout, stderr)
	case "history":
		return runHistory(args[1:], stdout, stderr)
	case "config":
		return runConfig(args[1:], stdout, stderr)
	case "feedback":
		return runFeedback(args[1:], stdout, stderr)
	case "shell":
		return runShell(args[1:], stdout, stderr)
	case "selftest":
		return runSelftest(args[1:], stdout, stderr)
	case "version":
		fmt.Fprintf(stdout, "%s (commit=%s, built=%s)\n", Version, Commit, BuildDate)
		return 0
	case "help", "--help", "-h":
		printHelp(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command: %s\n\n", args[0])
		printHelp(stderr)
		return 1
	}
}

func runPredict(args []string, stdout io.Writer, stderr io.Writer) int {
	args = normalizePredictArgs(args)
	fs := flag.NewFlagSet("predict", flag.ContinueOnError)
	fs.SetOutput(stderr)

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(stderr, "load config: %v\n", err)
		return 1
	}

	cwd, _ := os.Getwd()
	var (
		limit       = fs.Int("limit", 5, "number of suggestions to return")
		shell       = fs.String("shell", cfg.Shell, "shell type")
		asJSON      = fs.Bool("json", false, "output json")
		useCWD      = fs.String("cwd", cwd, "current working directory")
		debug       = fs.Bool("debug", false, "print debug information to stderr")
		copyTop     = fs.Bool("copy", false, "copy the selected or top command to clipboard")
		command     = fs.Bool("command-only", false, "print only the selected or top command")
		interactive = fs.Bool("interactive", false, "interactively choose a suggestion")
		realtime    = fs.Bool("realtime", false, "run on realtime fast path (semantic disabled unless semantic.realtime_enabled=true)")
		forceSem    = fs.Bool("semantic", false, "enable local semantic fallback even with --command-only")
		noSemantic  = fs.Bool("no-semantic", false, "disable local semantic fallback for this invocation")
	)
	if err := fs.Parse(args); err != nil {
		return 1
	}

	query := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if query == "" {
		fmt.Fprintln(stderr, "usage: cliai predict [flags] <query>")
		return 1
	}

	// Fast/slow path separation:
	// - Inline shell hooks invoke `cliai predict --command-only` (or `--realtime`), which stays
	//   millisecond-level with semantics disabled by default unless `semantic.realtime_enabled=true`
	//   or `--semantic` is explicitly passed (e.g., Ctrl+G semantic replace / `csc`).
	// - Explicit `cliai predict` and `cliai predict --interactive` enable local semantic fallback
	//   when `semantic.enabled=true` and `--no-semantic` is not set.
	isRealtimePath := *realtime || (*command && !*interactive && !*forceSem)
	semanticEnabled := cfg.Semantic.Enabled && !*noSemantic
	if isRealtimePath {
		semanticEnabled = cfg.Semantic.Enabled && cfg.Semantic.RealtimeEnabled && !*noSemantic
	}
	if *forceSem && !*noSemantic {
		semanticEnabled = true
	}

	projectCtx, err := project.DetectWithOptions(*useCWD, project.DetectOptions{
		IncludeGitStatus: !isRealtimePath,
	})
	if err != nil {
		fmt.Fprintf(stderr, "detect project context: %v\n", err)
		return 1
	}

	cachePath, err := config.HistoryCachePath()
	if err != nil {
		fmt.Fprintf(stderr, "resolve history cache: %v\n", err)
		return 1
	}

	cached, err := history.LoadCache(cachePath)
	if err != nil {
		fmt.Fprintf(stderr, "load cached history: %v\n", err)
		return 1
	}

	var live []history.Entry
	requestedShell := normalizeShell(*shell)
	historyPath := cfg.HistoryPath
	if requestedShell != normalizeShell(cfg.Shell) {
		if defaultPath := config.DefaultHistoryPath(requestedShell); defaultPath != "" && cfg.HistoryPath == config.DefaultHistoryPath(cfg.Shell) {
			historyPath = defaultPath
		}
	}
	stampPath, stampErr := config.HistoryStampPath()
	if stampErr != nil {
		stampPath = ""
	}
	// The realtime path is invoked by the zsh/bash/fish line editor on every
	// keystroke; it must not re-parse a multi-megabyte history file per keypress.
	// If the history file has not changed since the cache was built, one stat()
	// replaces the entire parse.
	if historyPath != "" && isRealtimePath && len(cached) > 0 && stampPath != "" {
		if current, ok := history.HistoryFileStamp(historyPath); ok {
			if saved, ok := history.LoadStamp(stampPath); ok && saved == current {
				historyPath = ""
			}
		}
	}
	if historyPath != "" {
		live, err = history.Import(historyPath, requestedShell, cfg.Local.MaxHistory)
		if err != nil && !os.IsNotExist(err) {
			fmt.Fprintf(stderr, "read %s history: %v\n", requestedShell, err)
		}
		if err == nil && stampPath != "" {
			if current, ok := history.HistoryFileStamp(historyPath); ok {
				_ = history.SaveStamp(stampPath, current)
			}
		}
	}

	allHistory := history.Merge(cached, live)
	feedbackPath, err := config.FeedbackPath()
	if err != nil {
		fmt.Fprintf(stderr, "resolve feedback path: %v\n", err)
		return 1
	}
	feedbackEntries, err := feedback.Load(feedbackPath)
	if err != nil {
		fmt.Fprintf(stderr, "load feedback: %v\n", err)
		return 1
	}

	var semMgr *semantic.Manager
	if semanticEnabled {
		semCachePath, _ := config.SemanticCachePath()
		semMgr = semantic.NewManager(semantic.Options{
			ModelPath:   cfg.Semantic.ModelPath,
			ModelSHA256: cfg.Semantic.ModelSHA256,
			CachePath:   semCachePath,
			Threshold:   cfg.Semantic.Threshold,
		})
		defer semMgr.Close()
	}

	engine := predict.NewWithSemantic(semMgr)
	request := predict.Request{
		Query:             query,
		CWD:               *useCWD,
		Shell:             normalizeShell(*shell),
		Limit:             *limit,
		Debug:             *debug,
		Project:           projectCtx,
		FeedbackBonuses:   feedback.CommandBonuses(query, feedbackEntries),
		SemanticEnabled:   semanticEnabled,
		SemanticThreshold: cfg.Semantic.Threshold,
		SemanticManager:   semMgr,
	}
	candidates, debugReport := engine.PredictWithDebug(request, allHistory)

	if *debug {
		printDebug(stderr, debugInfo{
			Query:          query,
			Shell:          normalizeShell(*shell),
			CWD:            *useCWD,
			HistoryEntries: len(allHistory),
			FeedbackCount:  len(feedbackEntries),
			Project:        projectCtx,
		}, candidates, debugReport)
	}

	if len(candidates) == 0 {
		fmt.Fprintln(stderr, "no suggestions found")
		return 1
	}

	if *interactive {
		selected, ok := chooseCandidate(candidates, stdout, stderr)
		if !ok {
			return 1
		}
		if err := feedback.Record(feedbackPath, query, selected.Command); err != nil {
			fmt.Fprintf(stderr, "record feedback: %v\n", err)
		} else if semMgr != nil {
			docText := strings.TrimSpace(selected.Command + " " + query)
			_, _ = semMgr.SyncDocuments([]semantic.Document{{Key: "history:" + selected.Command, Text: docText}}, true)
		}
		if *copyTop {
			if err := copyToClipboard(selected.Command); err != nil {
				fmt.Fprintf(stderr, "copy to clipboard: %v\n", err)
			}
		}
		fmt.Fprintln(stdout, selected.Command)
		return 0
	}

	if *copyTop {
		if err := copyToClipboard(candidates[0].Command); err != nil {
			fmt.Fprintf(stderr, "copy to clipboard: %v\n", err)
			return 1
		}
	}

	if *command {
		fmt.Fprintln(stdout, candidates[0].Command)
		return 0
	}

	if *asJSON {
		data, err := json.MarshalIndent(candidates, "", "  ")
		if err != nil {
			fmt.Fprintf(stderr, "encode json: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, string(data))
		return 0
	}

	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "COMMAND\tSOURCE\tRISK\tWHY")
	for _, candidate := range candidates {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", candidate.Command, candidate.Source, candidate.Risk, candidate.Reason)
	}
	_ = tw.Flush()
	return 0
}

func runHistory(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: cliai history import [--file path] [--shell bash|zsh|fish|powershell]")
		return 1
	}
	switch args[0] {
	case "import":
		fs := flag.NewFlagSet("history import", flag.ContinueOnError)
		fs.SetOutput(stderr)
		file := fs.String("file", "", "history file to import")
		shell := fs.String("shell", "", "shell format (powershell, bash, zsh, fish)")
		if err := fs.Parse(args[1:]); err != nil {
			return 1
		}

		cfg, err := config.Load()
		if err != nil {
			fmt.Fprintf(stderr, "load config: %v\n", err)
			return 1
		}

		targetShell := strings.TrimSpace(*shell)
		if targetShell == "" {
			targetShell = cfg.Shell
		}
		targetShell = normalizeShell(targetShell)

		source := strings.TrimSpace(*file)
		if source == "" {
			if strings.TrimSpace(*shell) != "" && targetShell != normalizeShell(cfg.Shell) {
				source = config.DefaultHistoryPath(targetShell)
			} else {
				source = cfg.HistoryPath
			}
		}
		if source == "" {
			fmt.Fprintln(stderr, "history path is empty")
			return 1
		}

		entries, err := history.Import(source, targetShell, cfg.Local.MaxHistory)
		if err != nil {
			fmt.Fprintf(stderr, "import history: %v\n", err)
			return 1
		}

		cachePath, err := config.HistoryCachePath()
		if err != nil {
			fmt.Fprintf(stderr, "resolve history cache: %v\n", err)
			return 1
		}
		if err := os.MkdirAll(filepath.Dir(cachePath), 0o700); err != nil {
			fmt.Fprintf(stderr, "prepare history cache directory: %v\n", err)
			return 1
		}
		if err := history.SaveCache(cachePath, entries); err != nil {
			fmt.Fprintf(stderr, "save history cache: %v\n", err)
			return 1
		}
		// Record which revision of the history file this cache was built from so
		// the realtime path can skip re-parsing it on every keystroke.
		if stampPath, err := config.HistoryStampPath(); err == nil {
			if current, ok := history.HistoryFileStamp(source); ok {
				_ = history.SaveStamp(stampPath, current)
			}
		}
		if cfg.Semantic.Enabled {
			if semCachePath, err := config.SemanticCachePath(); err == nil {
				semMgr := semantic.NewManager(semantic.Options{
					ModelPath:   cfg.Semantic.ModelPath,
					ModelSHA256: cfg.Semantic.ModelSHA256,
					CachePath:   semCachePath,
					Threshold:   cfg.Semantic.Threshold,
				})
				docs := predict.SemanticDocuments(predict.Builtins(), entries)
				_, _ = semMgr.SyncDocuments(docs, true)
				_ = semMgr.Close()
			}
		}
		fmt.Fprintf(stdout, "imported %d commands from %s\n", len(entries), source)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown history subcommand: %s\n", args[0])
		return 1
	}
}

func runConfig(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: cliai config [show|set <key> <value>]")
		return 1
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(stderr, "load config: %v\n", err)
		return 1
	}

	switch args[0] {
	case "show":
		data, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			fmt.Fprintf(stderr, "encode config: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, string(data))
		return 0
	case "set":
		if len(args) < 3 {
			fmt.Fprintln(stderr, "usage: cliai config set <key> <value>")
			return 1
		}
		if err := config.Set(cfg, args[1], strings.Join(args[2:], " ")); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := config.Save(cfg); err != nil {
			fmt.Fprintf(stderr, "save config: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "updated %s\n", args[1])
		return 0
	default:
		fmt.Fprintf(stderr, "unknown config subcommand: %s\n", args[0])
		return 1
	}
}

func runFeedback(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: cliai feedback [show|accept]")
		return 1
	}

	path, err := config.FeedbackPath()
	if err != nil {
		fmt.Fprintf(stderr, "resolve feedback path: %v\n", err)
		return 1
	}

	switch args[0] {
	case "show":
		fs := flag.NewFlagSet("feedback show", flag.ContinueOnError)
		fs.SetOutput(stderr)
		asJSON := fs.Bool("json", false, "output json")
		if err := fs.Parse(args[1:]); err != nil {
			return 1
		}

		entries, err := feedback.Load(path)
		if err != nil {
			fmt.Fprintf(stderr, "load feedback: %v\n", err)
			return 1
		}
		if entries == nil {
			entries = []feedback.Entry{}
		}
		if *asJSON {
			data, err := json.MarshalIndent(entries, "", "  ")
			if err != nil {
				fmt.Fprintf(stderr, "encode json: %v\n", err)
				return 1
			}
			fmt.Fprintln(stdout, string(data))
			return 0
		}
		tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "COUNT\tQUERY\tCOMMAND\tLAST_ACCEPTED")
		for _, entry := range entries {
			fmt.Fprintf(tw, "%d\t%s\t%s\t%s\n", entry.Count, entry.Query, entry.Command, entry.LastAccepted.Format(time.RFC3339))
		}
		_ = tw.Flush()
		return 0
	case "accept":
		fs := flag.NewFlagSet("feedback accept", flag.ContinueOnError)
		fs.SetOutput(stderr)
		query := fs.String("query", "", "original user query")
		if err := fs.Parse(args[1:]); err != nil {
			return 1
		}
		command := strings.TrimSpace(strings.Join(fs.Args(), " "))
		if command == "" {
			fmt.Fprintln(stderr, "usage: cliai feedback accept --query <query> <command>")
			return 1
		}
		if err := feedback.Record(path, *query, command); err != nil {
			fmt.Fprintf(stderr, "record feedback: %v\n", err)
			return 1
		}
		if cfg, err := config.Load(); err == nil && cfg.Semantic.Enabled {
			if semCachePath, err := config.SemanticCachePath(); err == nil {
				semMgr := semantic.NewManager(semantic.Options{
					ModelPath:   cfg.Semantic.ModelPath,
					ModelSHA256: cfg.Semantic.ModelSHA256,
					CachePath:   semCachePath,
					Threshold:   cfg.Semantic.Threshold,
				})
				docText := strings.TrimSpace(command + " " + *query)
				_, _ = semMgr.SyncDocuments([]semantic.Document{{Key: "history:" + command, Text: docText}}, true)
				_ = semMgr.Close()
			}
		}
		fmt.Fprintln(stdout, "feedback recorded")
		return 0
	default:
		fmt.Fprintf(stderr, "unknown feedback subcommand: %s\n", args[0])
		return 1
	}
}

func runShell(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) < 2 {
		printShellUsage(stderr)
		return 1
	}

	targetShell := strings.ToLower(strings.TrimSpace(args[1]))
	switch targetShell {
	case "pwsh":
		targetShell = "powershell"
	}
	switch targetShell {
	case "powershell", "powershell-helpers", "bash", "zsh", "fish":
	default:
		printShellUsage(stderr)
		return 1
	}

	switch args[0] {
	case "init":
		snippet, err := shellInitSnippet(targetShell)
		if err != nil {
			fmt.Fprintln(stderr, err.Error())
			return 1
		}
		fmt.Fprintln(stdout, snippet)
		return 0
	case "install":
		if targetShell == "powershell" {
			return runShellInstallPowerShell(stdout, stderr)
		}
		if targetShell == "powershell-helpers" {
			return runShellInstallPowerShellHelpers(stdout, stderr)
		}
		return runShellInstallPOSIX(targetShell, stdout, stderr)
	default:
		printShellUsage(stderr)
		return 1
	}
}

func runSelftest(args []string, stdout io.Writer, stderr io.Writer) int {
	fs := flag.NewFlagSet("selftest", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "output json")
	if err := fs.Parse(args); err != nil {
		return 1
	}

	cwd, _ := os.Getwd()
	projectCtx, projectErr := project.Detect(cwd)
	cfg, configErr := config.Load()
	cachePath, cacheErr := config.HistoryCachePath()
	feedbackPath, feedbackErr := config.FeedbackPath()
	semCachePath, semCacheErr := config.SemanticCachePath()

	type semanticStatus struct {
		Enabled         bool    `json:"enabled"`
		RealtimeEnabled bool    `json:"realtime_enabled"`
		Threshold       float64 `json:"threshold"`
		ModelPath       string  `json:"model_path,omitempty"`
		ModelSHA256Set  bool    `json:"model_sha256_set"`
		CachePathOK     bool    `json:"cache_path_ok"`
		LazyLoaded      bool    `json:"lazy_loaded"`
	}

	type result struct {
		Version        string          `json:"version"`
		Commit         string          `json:"commit"`
		BuildDate      string          `json:"build_date"`
		OS             string          `json:"os"`
		Arch           string          `json:"arch"`
		Shell          string          `json:"shell,omitempty"`
		PackageManager string          `json:"package_manager,omitempty"`
		ClipboardTool  string          `json:"clipboard_tool,omitempty"`
		ConfigOK       bool            `json:"config_ok"`
		CachePathOK    bool            `json:"cache_path_ok"`
		FeedbackOK     bool            `json:"feedback_path_ok"`
		Semantic       semanticStatus  `json:"semantic"`
		ProjectCtx     project.Context `json:"project_context"`
		Errors         []string        `json:"errors,omitempty"`
		HistoryPath    string          `json:"history_path"`
	}

	clipName, _, _ := clipboardCommand(runtime.GOOS, exec.LookPath)
	out := result{
		Version:        Version,
		Commit:         Commit,
		BuildDate:      BuildDate,
		OS:             runtime.GOOS,
		Arch:           runtime.GOARCH,
		PackageManager: predict.ActivePackageManagerName(),
		ClipboardTool:  clipName,
		ConfigOK:       configErr == nil,
		CachePathOK:    cacheErr == nil && strings.TrimSpace(cachePath) != "",
		FeedbackOK:     feedbackErr == nil && strings.TrimSpace(feedbackPath) != "",
		Semantic: semanticStatus{
			CachePathOK: semCacheErr == nil && strings.TrimSpace(semCachePath) != "",
			LazyLoaded:  false,
		},
		ProjectCtx: projectCtx,
	}
	if configErr == nil {
		out.Shell = cfg.Shell
		out.HistoryPath = cfg.HistoryPath
		out.Semantic.Enabled = cfg.Semantic.Enabled
		out.Semantic.RealtimeEnabled = cfg.Semantic.RealtimeEnabled
		out.Semantic.Threshold = cfg.Semantic.Threshold
		out.Semantic.ModelPath = cfg.Semantic.ModelPath
		out.Semantic.ModelSHA256Set = strings.TrimSpace(cfg.Semantic.ModelSHA256) != ""
	}
	if configErr != nil {
		out.Errors = append(out.Errors, configErr.Error())
	}
	if projectErr != nil {
		out.Errors = append(out.Errors, projectErr.Error())
	}
	if cacheErr != nil {
		out.Errors = append(out.Errors, cacheErr.Error())
	}
	if feedbackErr != nil {
		out.Errors = append(out.Errors, feedbackErr.Error())
	}
	if semCacheErr != nil {
		out.Errors = append(out.Errors, semCacheErr.Error())
	}

	if *asJSON {
		data, err := json.MarshalIndent(out, "", "  ")
		if err != nil {
			fmt.Fprintf(stderr, "encode json: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, string(data))
	} else {
		fmt.Fprintf(stdout, "version: %s\ncommit: %s\nbuild_date: %s\nos: %s/%s\nshell: %s\npackage_manager: %s\nclipboard_tool: %s\nconfig_ok: %t\ncache_path_ok: %t\nfeedback_path_ok: %t\nsemantic_enabled: %t\nsemantic_realtime_enabled: %t\nsemantic_threshold: %.2f\nproject_types: %s\n",
			out.Version, out.Commit, out.BuildDate, out.OS, out.Arch, out.Shell, out.PackageManager, out.ClipboardTool, out.ConfigOK, out.CachePathOK, out.FeedbackOK, out.Semantic.Enabled, out.Semantic.RealtimeEnabled, out.Semantic.Threshold, strings.Join(out.ProjectCtx.ProjectTypes, ","))
	}
	if len(out.Errors) > 0 {
		return 1
	}
	return 0
}

func powershellSnippet() string {
	return `function Resolve-CliaiQuery {
  param(
    [string]$Query,
    [string[]]$QueryParts
  )

  if (-not [string]::IsNullOrWhiteSpace($Query)) {
    return $Query
  }
  return ($QueryParts -join ' ').Trim()
}

function Get-CliaiExecutable {
  $command = Get-Command cliai -ErrorAction SilentlyContinue
  if ($null -eq $command) {
    throw "cliai is not in PATH. Reopen the terminal, or run 'go build -o .\cliai.exe .' and add the binary to PATH."
  }
  return $command.Source
}

function Invoke-CliaiSuggestion {
  param(
    [Parameter(Position=0)]
    [string]$Query,
    [Parameter(ValueFromRemainingArguments=$true)]
    [string[]]$QueryParts
  )

  $resolvedQuery = Resolve-CliaiQuery -Query $Query -QueryParts $QueryParts
  if ([string]::IsNullOrWhiteSpace($resolvedQuery)) {
    return
  }

  $exe = Get-CliaiExecutable
  & $exe predict --shell powershell --cwd $PWD.Path --limit 5 -- $resolvedQuery
}

function Invoke-CliaiInteractiveSuggestion {
  param(
    [Parameter(Position=0)]
    [string]$Query,
    [Parameter(ValueFromRemainingArguments=$true)]
    [string[]]$QueryParts
  )

  $resolvedQuery = Resolve-CliaiQuery -Query $Query -QueryParts $QueryParts
  if ([string]::IsNullOrWhiteSpace($resolvedQuery)) {
    return
  }

  $exe = Get-CliaiExecutable
  & $exe predict --shell powershell --cwd $PWD.Path --interactive --copy -- $resolvedQuery
}

function Get-CliaiTopCommand {
  param(
    [Parameter(Position=0)]
    [string]$Query,
    [Parameter(ValueFromRemainingArguments=$true)]
    [string[]]$QueryParts
  )

  $resolvedQuery = Resolve-CliaiQuery -Query $Query -QueryParts $QueryParts
  if ([string]::IsNullOrWhiteSpace($resolvedQuery)) {
    return
  }

  $exe = Get-CliaiExecutable
  & $exe predict --shell powershell --cwd $PWD.Path --command-only -- $resolvedQuery
}

Set-Alias -Name csg -Value Invoke-CliaiSuggestion -Scope Global
Set-Alias -Name csi -Value Invoke-CliaiInteractiveSuggestion -Scope Global
Set-Alias -Name csc -Value Get-CliaiTopCommand -Scope Global

Register-ArgumentCompleter -CommandName csg -ScriptBlock {
  param($commandName, $parameterName, $wordToComplete, $commandAst, $fakeBoundParameters)

  try {
    $text = $commandAst.Extent.Text
    if ($text.Length -le $commandName.Length) {
      return
    }
    $query = $text.Substring($commandName.Length).Trim()
    if ([string]::IsNullOrWhiteSpace($query)) {
      return
    }

    $exe = Get-CliaiExecutable
    & $exe predict --shell powershell --cwd $PWD.Path --command-only -- $query | ForEach-Object {
      [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
    }
  } catch {
    return
  }
}`
}

func printHelp(w io.Writer) {
	fmt.Fprintln(w, "cliai: local-first command prediction and completion CLI")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Commands:")
	fmt.Fprintln(w, "  predict <query>          Predict commands from a fragment or natural language")
	fmt.Fprintln(w, "  predictor serve          Start the local predictor bridge for PowerShell")
	fmt.Fprintln(w, "  history import           Import shell history into the local cache")
	fmt.Fprintln(w, "  config show              Show current config")
	fmt.Fprintln(w, "  config set <key> <value> Update config values")
	fmt.Fprintln(w, "  feedback show            Show accepted suggestions")
	fmt.Fprintln(w, "  feedback accept          Record a selected suggestion")
	fmt.Fprintln(w, "  shell init <shell>       Print the shell integration snippet for powershell, bash, zsh, or fish")
	fmt.Fprintln(w, "  shell install <shell>    Install the shell integration into your profile")
	fmt.Fprintln(w, "  shell install powershell-helpers  Install only the PowerShell helper aliases (csg/csi/csc)")
	fmt.Fprintln(w, "  selftest                 Run local smoke checks")
	fmt.Fprintln(w, "  version                  Print version/build metadata")
}

func printShellUsage(w io.Writer) {
	fmt.Fprintln(w, "usage: cliai shell [init|install] [powershell|powershell-helpers|bash|zsh|fish]")
}

func normalizePredictArgs(args []string) []string {
	if len(args) == 0 {
		return args
	}

	flagValues := map[string]bool{
		"--limit": true,
		"--shell": true,
		"--cwd":   true,
	}
	flagOnly := map[string]bool{
		"--json":         true,
		"--debug":        true,
		"--copy":         true,
		"--command-only": true,
		"--interactive":  true,
		"--realtime":     true,
		"--semantic":     true,
		"--no-semantic":  true,
	}

	consumeFront := 0
	sawSeparator := false
	var frontFlags []string
	for consumeFront < len(args) {
		token := args[consumeFront]
		if flagOnly[token] {
			frontFlags = append(frontFlags, token)
			consumeFront++
			continue
		}
		if flagValues[token] && consumeFront+1 < len(args) {
			frontFlags = append(frontFlags, token, args[consumeFront+1])
			consumeFront += 2
			continue
		}
		if token == "--" {
			sawSeparator = true
			consumeFront++
		}
		break
	}

	if sawSeparator {
		result := make([]string, 0, len(frontFlags)+1+len(args)-consumeFront)
		result = append(result, frontFlags...)
		result = append(result, "--")
		result = append(result, args[consumeFront:]...)
		return result
	}

	trailingStart := len(args)
	var trailingFlags []string
	for trailingStart > consumeFront {
		token := args[trailingStart-1]
		if flagOnly[token] {
			trailingFlags = append([]string{token}, trailingFlags...)
			trailingStart--
			continue
		}
		if trailingStart-2 >= consumeFront && flagValues[args[trailingStart-2]] {
			trailingFlags = append([]string{args[trailingStart-2], args[trailingStart-1]}, trailingFlags...)
			trailingStart -= 2
			continue
		}
		break
	}

	middle := args[consumeFront:trailingStart]
	if len(middle) > 0 && middle[0] == "--" {
		middle = middle[1:]
	}
	result := make([]string, 0, len(frontFlags)+len(trailingFlags)+len(middle)+1)
	result = append(result, frontFlags...)
	result = append(result, trailingFlags...)
	if len(middle) > 0 && strings.HasPrefix(middle[0], "-") {
		result = append(result, "--")
	}
	result = append(result, middle...)
	return result
}

func normalizeShell(shell string) string {
	switch strings.ToLower(strings.TrimSpace(shell)) {
	case "", "powershell", "pwsh":
		return "powershell"
	default:
		return strings.ToLower(strings.TrimSpace(shell))
	}
}

type debugInfo struct {
	Query          string
	Shell          string
	CWD            string
	HistoryEntries int
	FeedbackCount  int
	Project        project.Context
}

const maxDebugRejectedCandidates = 20

func printDebug(w io.Writer, info debugInfo, candidates []predict.Candidate, report predict.DebugReport) {
	fmt.Fprintf(w, "debug query=%q shell=%s cwd=%s history_entries=%d feedback_entries=%d project_types=%s package_manager=%s git_dirty=%t git_untracked=%d\n",
		info.Query, info.Shell, info.CWD, info.HistoryEntries, info.FeedbackCount, strings.Join(info.Project.ProjectTypes, ","), info.Project.PackageManager, info.Project.Git.Dirty, info.Project.Git.UntrackedCount)
	fmt.Fprintf(w, "debug semantic enabled=%t triggered=%t skip_reason=%q backend=%q model=%q threshold=%.2f load_ms=%.2f query_embed_ms=%.2f cache_hits=%d cache_misses=%d\n",
		report.Semantic.Enabled, report.Semantic.Triggered, report.Semantic.SkipReason, report.Semantic.Backend, report.Semantic.ModelID, report.Semantic.Threshold, report.Semantic.LoadMs, report.Semantic.QueryEmbedMs, report.Semantic.CacheHits, report.Semantic.CacheMisses)
	if report.Semantic.FallbackNote != "" {
		fmt.Fprintf(w, "debug semantic_note=%q\n", report.Semantic.FallbackNote)
	}
	for index, candidate := range candidates {
		fmt.Fprintf(w, "debug candidate[%d] score=%.2f (rule=%.2f semantic=%.2f sim=%.2f usage=%.2f) source=%s risk=%s command=%q reason=%q details=%q\n",
			index, candidate.Score, candidate.Breakdown.Rule, candidate.Breakdown.Semantic, candidate.Breakdown.Similarity, candidate.Breakdown.UsageFeedback, candidate.Source, candidate.Risk, candidate.Command, candidate.Reason, candidate.Details)
	}
	rejectedCount := len(report.Rejected)
	if rejectedCount > maxDebugRejectedCandidates {
		rejectedCount = maxDebugRejectedCandidates
	}
	for index := 0; index < rejectedCount; index++ {
		rejected := report.Rejected[index]
		fmt.Fprintf(w, "debug rejected[%d] score=%.2f source=%s command=%q reason=%q\n",
			index, rejected.Score, rejected.Source, rejected.Command, rejected.Reason)
	}
	if len(report.Rejected) > rejectedCount {
		fmt.Fprintf(w, "debug rejected_truncated=%d\n", len(report.Rejected)-rejectedCount)
	}
}

func chooseCandidate(candidates []predict.Candidate, stdout io.Writer, stderr io.Writer) (predict.Candidate, bool) {
	reader := bufio.NewReader(os.Stdin)
	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "#\tCOMMAND\tSOURCE\tRISK\tWHY")
	for index, candidate := range candidates {
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\n", index+1, candidate.Command, candidate.Source, candidate.Risk, candidate.Reason)
	}
	_ = tw.Flush()
	fmt.Fprint(stdout, "选择编号并按回车: ")
	line, err := reader.ReadString('\n')
	if err != nil && (!errors.Is(err, io.EOF) || strings.TrimSpace(line) == "") {
		fmt.Fprintf(stderr, "read selection: %v\n", err)
		return predict.Candidate{}, false
	}
	selected, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || selected < 1 || selected > len(candidates) {
		fmt.Fprintln(stderr, "invalid selection")
		return predict.Candidate{}, false
	}
	return candidates[selected-1], true
}

func copyToClipboard(value string) error {
	name, args, err := clipboardCommand(runtime.GOOS, exec.LookPath)
	if err != nil {
		return err
	}
	cmd := exec.Command(name, args...)
	cmd.Stdin = strings.NewReader(value)
	return cmd.Run()
}

func clipboardCommand(goos string, lookPath func(file string) (string, error)) (string, []string, error) {
	switch goos {
	case "windows":
		return "cmd", []string{"/c", "clip"}, nil
	case "darwin":
		if _, err := lookPath("pbcopy"); err != nil {
			return "", nil, fmt.Errorf("clipboard tool not found: pbcopy")
		}
		return "pbcopy", nil, nil
	default:
		type candidate struct {
			name string
			args []string
		}
		candidates := make([]candidate, 0, 4)
		// Prefer wl-copy when running under Wayland, or xclip/xsel when only X11 DISPLAY is set,
		// and fall back to clip.exe on WSL2 when no native Linux clipboard utility is installed.
		if strings.TrimSpace(os.Getenv("WAYLAND_DISPLAY")) != "" {
			candidates = append(candidates,
				candidate{name: "wl-copy"},
				candidate{name: "xclip", args: []string{"-selection", "clipboard"}},
				candidate{name: "xsel", args: []string{"--clipboard", "--input"}},
			)
		} else if strings.TrimSpace(os.Getenv("DISPLAY")) != "" {
			candidates = append(candidates,
				candidate{name: "xclip", args: []string{"-selection", "clipboard"}},
				candidate{name: "xsel", args: []string{"--clipboard", "--input"}},
				candidate{name: "wl-copy"},
			)
		} else {
			candidates = append(candidates,
				candidate{name: "wl-copy"},
				candidate{name: "xclip", args: []string{"-selection", "clipboard"}},
				candidate{name: "xsel", args: []string{"--clipboard", "--input"}},
			)
		}
		if strings.TrimSpace(os.Getenv("WSL_DISTRO_NAME")) != "" || strings.TrimSpace(os.Getenv("WSL_INTEROP")) != "" {
			candidates = append(candidates, candidate{name: "clip.exe"})
		}
		for _, item := range candidates {
			if _, err := lookPath(item.name); err == nil {
				return item.name, item.args, nil
			}
		}
		return "", nil, errors.New("clipboard tool not found: install wl-copy, xclip, or xsel")
	}
}
