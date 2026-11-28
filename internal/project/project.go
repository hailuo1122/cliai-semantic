package project

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Context struct {
	CWD            string     `json:"cwd"`
	ProjectTypes   []string   `json:"project_types"`
	PackageManager string     `json:"package_manager,omitempty"`
	IsGitRepo      bool       `json:"is_git_repo"`
	Git            GitContext `json:"git,omitempty"`
	Files          []string   `json:"files"`
	Directories    []string   `json:"directories"`
}

// GitContext holds strictly lightweight local git metadata (status counts and
// relative paths only; never file contents).
type GitContext struct {
	Branch         string   `json:"branch,omitempty"`
	Dirty          bool     `json:"dirty,omitempty"`
	StagedCount    int      `json:"staged_count,omitempty"`
	ModifiedCount  int      `json:"modified_count,omitempty"`
	UntrackedCount int      `json:"untracked_count,omitempty"`
	ChangedFiles   []string `json:"changed_files,omitempty"`
}

// DetectOptions controls optional lightweight enrichment steps.
type DetectOptions struct {
	IncludeGitStatus bool
}

func Detect(cwd string) (Context, error) {
	return DetectWithOptions(cwd, DetectOptions{IncludeGitStatus: false})
}

func DetectWithOptions(cwd string, opts DetectOptions) (Context, error) {
	ctx := Context{CWD: cwd}
	if strings.TrimSpace(cwd) == "" {
		return ctx, nil
	}

	entries, err := os.ReadDir(cwd)
	if err != nil {
		return ctx, err
	}

	typeSet := map[string]struct{}{}
	markCurrentDirContext(&ctx, typeSet, entries)
	if err := markAncestorProjectContext(&ctx, typeSet, cwd); err != nil {
		return ctx, err
	}

	for kind := range typeSet {
		ctx.ProjectTypes = append(ctx.ProjectTypes, kind)
	}

	sort.Strings(ctx.ProjectTypes)
	sort.Strings(ctx.Files)
	sort.Strings(ctx.Directories)

	if ctx.PackageManager == "" && contains(ctx.ProjectTypes, "node") {
		ctx.PackageManager = "npm"
	}

	if opts.IncludeGitStatus && ctx.IsGitRepo {
		ctx.Git = detectGitStatus(cwd)
	}

	return ctx, nil
}

const (
	gitStatusTimeout   = 80 * time.Millisecond
	maxGitChangedFiles = 10
)

func detectGitStatus(cwd string) GitContext {
	runCtx, cancel := context.WithTimeout(context.Background(), gitStatusTimeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, "git", "status", "--porcelain=v1", "-b", "--untracked-files=normal")
	cmd.Dir = cwd
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Start(); err != nil {
		return GitContext{}
	}

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	select {
	case err := <-done:
		if err != nil {
			return GitContext{}
		}
		return parseGitStatusPorcelain(out.String())
	case <-runCtx.Done():
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		// Never block the CLI waiting on slow/stuck git subprocess teardown.
		return GitContext{}
	}
}

func parseGitStatusPorcelain(output string) GitContext {
	var gc GitContext
	lines := strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n")
	for _, line := range lines {
		if len(line) < 3 {
			continue
		}
		if strings.HasPrefix(line, "## ") {
			header := strings.TrimSpace(strings.TrimPrefix(line, "## "))
			if idx := strings.Index(header, "..."); idx >= 0 {
				header = header[:idx]
			}
			header = strings.TrimPrefix(header, "No commits yet on ")
			header = strings.TrimPrefix(header, "Initial commit on ")
			gc.Branch = strings.TrimSpace(header)
			continue
		}

		x := line[0]
		y := line[1]
		path := strings.TrimSpace(line[3:])
		if idx := strings.Index(path, " -> "); idx >= 0 {
			path = strings.TrimSpace(path[idx+4:])
		}
		path = strings.Trim(path, `"`)

		if x == '?' && y == '?' {
			gc.UntrackedCount++
			gc.Dirty = true
		} else {
			if x != ' ' && x != '?' {
				gc.StagedCount++
				gc.Dirty = true
			}
			if y != ' ' && y != '?' {
				gc.ModifiedCount++
				gc.Dirty = true
			}
		}

		if path != "" && len(gc.ChangedFiles) < maxGitChangedFiles {
			gc.ChangedFiles = append(gc.ChangedFiles, path)
		}
	}
	return gc
}

func markCurrentDirContext(ctx *Context, typeSet map[string]struct{}, entries []os.DirEntry) {
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			ctx.Directories = append(ctx.Directories, name)
			if name == ".git" {
				ctx.IsGitRepo = true
				typeSet["git"] = struct{}{}
			}
			continue
		}

		ctx.Files = append(ctx.Files, name)
		applyProjectMarker(ctx, typeSet, name)
	}
}

func markAncestorProjectContext(ctx *Context, typeSet map[string]struct{}, cwd string) error {
	if ctx.IsGitRepo {
		return nil
	}
	const maxAncestorDepth = 16
	current := filepath.Clean(cwd)
	parent := filepath.Dir(current)
	for depth := 0; parent != current && depth < maxAncestorDepth; depth++ {
		entries, err := os.ReadDir(parent)
		if err != nil {
			if os.IsPermission(err) || os.IsNotExist(err) {
				return nil
			}
			return err
		}
		for _, entry := range entries {
			applyProjectMarker(ctx, typeSet, entry.Name())
		}
		if ctx.IsGitRepo {
			return nil
		}
		current = parent
		parent = filepath.Dir(current)
	}
	return nil
}

func applyProjectMarker(ctx *Context, typeSet map[string]struct{}, name string) {
	switch strings.ToLower(name) {
	case "go.mod":
		typeSet["go"] = struct{}{}
	case "package.json":
		typeSet["node"] = struct{}{}
	case "pnpm-lock.yaml":
		typeSet["node"] = struct{}{}
		if ctx.PackageManager == "" {
			ctx.PackageManager = "pnpm"
		}
	case "package-lock.json":
		typeSet["node"] = struct{}{}
		if ctx.PackageManager == "" {
			ctx.PackageManager = "npm"
		}
	case "bun.lockb", "bun.lock":
		typeSet["node"] = struct{}{}
		if ctx.PackageManager == "" {
			ctx.PackageManager = "bun"
		}
	case "yarn.lock":
		typeSet["node"] = struct{}{}
		if ctx.PackageManager == "" {
			ctx.PackageManager = "yarn"
		}
	case "cargo.toml":
		typeSet["rust"] = struct{}{}
	case "makefile", "gnumakefile":
		typeSet["make"] = struct{}{}
	case "requirements.txt", "pyproject.toml":
		typeSet["python"] = struct{}{}
	case "dockerfile", "docker-compose.yml", "docker-compose.yaml", "compose.yml", "compose.yaml":
		typeSet["docker"] = struct{}{}
	case ".git":
		ctx.IsGitRepo = true
		typeSet["git"] = struct{}{}
	}
}

func MatchDirectory(ctx Context, token string) string {
	token = normalize(token)
	if token == "" {
		return ""
	}
	for _, name := range ctx.Directories {
		if strings.Contains(normalize(name), token) {
			return filepath.Clean(name)
		}
	}
	return ""
}

func MatchFile(ctx Context, token string) string {
	token = normalize(token)
	if token == "" {
		return ""
	}
	for _, name := range ctx.Files {
		if strings.Contains(normalize(name), token) {
			return filepath.Clean(name)
		}
	}
	return ""
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func normalize(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.NewReplacer("\\", " ", "/", " ", "_", " ", "-", " ").Replace(value)
	return strings.Join(strings.Fields(value), " ")
}
