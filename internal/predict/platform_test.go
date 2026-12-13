package predict

import (
	"errors"
	"strings"
	"testing"

	"github.com/hailuo1122/cliai-semantic/internal/history"
	"github.com/hailuo1122/cliai-semantic/internal/project"
	"github.com/hailuo1122/cliai-semantic/internal/semantic"
)

func TestDetectPackageManagerAcrossLinuxDistrosAndMacOS(t *testing.T) {
	cases := []struct {
		name      string
		goos      string
		available map[string]bool
		want      PackageManager
	}{
		{
			name:      "macos defaults to brew",
			goos:      "darwin",
			available: map[string]bool{},
			want:      PkgManagerBrew,
		},
		{
			name:      "debian ubuntu apt",
			goos:      "linux",
			available: map[string]bool{"apt-get": true, "apt": true},
			want:      PkgManagerApt,
		},
		{
			name:      "fedora rhel dnf",
			goos:      "linux",
			available: map[string]bool{"dnf": true},
			want:      PkgManagerDnf,
		},
		{
			name:      "arch pacman",
			goos:      "linux",
			available: map[string]bool{"pacman": true},
			want:      PkgManagerPacman,
		},
		{
			name:      "opensuse zypper",
			goos:      "linux",
			available: map[string]bool{"zypper": true},
			want:      PkgManagerZypper,
		},
		{
			name:      "alpine apk",
			goos:      "linux",
			available: map[string]bool{"apk": true},
			want:      PkgManagerApk,
		},
		{
			name:      "linuxbrew fallback when no distro pm",
			goos:      "linux",
			available: map[string]bool{"brew": true},
			want:      PkgManagerBrew,
		},
		{
			name:      "windows defaults to winget",
			goos:      "windows",
			available: map[string]bool{},
			want:      PkgManagerWinget,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := detectPackageManager(tc.goos, func(bin string) (string, error) {
				if tc.available[bin] {
					return "/usr/bin/" + bin, nil
				}
				return "", errors.New("not found")
			})
			if got != tc.want {
				t.Fatalf("detectPackageManager(%q) = %q, want %q", tc.goos, got, tc.want)
			}
		})
	}
}

func TestPackageManagerEnvOverrideDrivesTemplates(t *testing.T) {
	cases := []struct {
		pm          string
		wantInstall string
		wantUpgrade string
	}{
		{pm: "brew", wantInstall: "brew install ripgrep", wantUpgrade: "brew upgrade"},
		{pm: "dnf", wantInstall: "sudo dnf install ripgrep", wantUpgrade: "sudo dnf upgrade"},
		{pm: "pacman", wantInstall: "sudo pacman -S ripgrep", wantUpgrade: "sudo pacman -Syu"},
		{pm: "zypper", wantInstall: "sudo zypper install ripgrep", wantUpgrade: "sudo zypper update"},
		{pm: "apk", wantInstall: "sudo apk add ripgrep", wantUpgrade: "sudo apk upgrade"},
	}

	for _, tc := range cases {
		t.Run(tc.pm, func(t *testing.T) {
			t.Setenv("CLIAI_PACKAGE_MANAGER", tc.pm)
			engine := New()
			cands := engine.Predict(Request{
				Query: "安装 ripgrep",
				Shell: "zsh",
				Limit: 5,
			}, nil)
			if len(cands) == 0 || cands[0].Command != tc.wantInstall {
				t.Fatalf("expected top install candidate %q for %s, got %#v", tc.wantInstall, tc.pm, cands)
			}

			upCands := engine.Predict(Request{
				Query: "升级",
				Shell: "zsh",
				Limit: 5,
			}, nil)
			foundUpgrade := false
			for _, c := range upCands {
				if c.Command == tc.wantUpgrade {
					foundUpgrade = true
					break
				}
			}
			if !foundUpgrade {
				t.Fatalf("expected upgrade candidate %q for %s, got %#v", tc.wantUpgrade, tc.pm, upCands)
			}
		})
	}
}

func TestLinuxAndMacOSSpecificBuiltinsAndSemanticRecall(t *testing.T) {
	mgr := semantic.NewManager(semantic.Options{Threshold: 0.55})
	defer mgr.Close()

	t.Run("linux builtins and semantic queries", func(t *testing.T) {
		engine := &Predictor{
			builtins: builtinsForPlatform("linux", PkgManagerApt),
			semantic: mgr,
		}

		// Ensure macOS-only builtins are excluded on Linux.
		for _, b := range engine.builtins {
			if b.Command == "vm_stat" || b.Command == "launchctl list" || b.Command == "open ." {
				t.Fatalf("unexpected macOS-only builtin on Linux: %q", b.Command)
			}
		}

		queries := []struct {
			query string
			want  []string
		}{
			{query: "看看哪些后台服务在跑", want: []string{"systemctl list-units --type=service --state=running"}},
			{query: "查看系统服务日志", want: []string{"journalctl -xe --no-pager -n 50"}},
			{query: "看看本机IP地址", want: []string{"ip -brief addr"}},
			{query: "哪个进程占着端口", want: []string{"ss -tulpn", "lsof -i -P -n | grep LISTEN"}},
			{query: "剩余内存还有多少", want: []string{"free -h"}},
		}

		for _, tc := range queries {
			cands := engine.Predict(Request{
				Query:             tc.query,
				Shell:             "bash",
				Limit:             5,
				SemanticEnabled:   true,
				SemanticThreshold: 0.55,
				SemanticManager:   mgr,
			}, nil)
			if len(cands) == 0 {
				t.Fatalf("expected Linux candidates for %q, got none", tc.query)
			}
			matched := false
			for _, w := range tc.want {
				if cands[0].Command == w {
					matched = true
					break
				}
			}
			if !matched {
				t.Fatalf("Linux query %q: top=%q want one of %v (all=%#v)", tc.query, cands[0].Command, tc.want, cands)
			}
		}
	})

	t.Run("macos builtins and semantic queries", func(t *testing.T) {
		engine := &Predictor{
			builtins: builtinsForPlatform("darwin", PkgManagerBrew),
			semantic: mgr,
		}

		// Ensure Linux-only builtins are excluded on macOS.
		for _, b := range engine.builtins {
			if b.Command == "free -h" || b.Command == "ss -tulpn" || b.Command == "systemctl list-units --type=service --state=running" {
				t.Fatalf("unexpected Linux-only builtin on macOS: %q", b.Command)
			}
		}

		queries := []struct {
			query string
			want  []string
		}{
			{query: "在访达里打开当前目录", want: []string{"open ."}},
			{query: "看看本机IP地址", want: []string{"ifconfig | grep 'inet '"}},
			{query: "剩余内存还有多少", want: []string{"vm_stat", "top -l 1 | head -n 10"}},
			{query: "查看后台服务列表", want: []string{"brew services list", "launchctl list"}},
			{query: "哪个进程占着端口", want: []string{"lsof -i -P -n | grep LISTEN"}},
		}

		for _, tc := range queries {
			cands := engine.Predict(Request{
				Query:             tc.query,
				Shell:             "zsh",
				Limit:             5,
				SemanticEnabled:   true,
				SemanticThreshold: 0.55,
				SemanticManager:   mgr,
			}, nil)
			if len(cands) == 0 {
				t.Fatalf("expected macOS candidates for %q, got none", tc.query)
			}
			matched := false
			for _, w := range tc.want {
				if cands[0].Command == w {
					matched = true
					break
				}
			}
			if !matched {
				t.Fatalf("macOS query %q: top=%q want one of %v (all=%#v)", tc.query, cands[0].Command, tc.want, cands)
			}
		}
	})
}

func TestRustAndBunProjectContextPredictions(t *testing.T) {
	engine := New()

	rustCtx := project.Context{
		CWD:          "/home/dev/my-rust-app",
		ProjectTypes: []string{"git", "rust"},
		IsGitRepo:    true,
	}
	cands := engine.Predict(Request{
		Query:   "run tests",
		Shell:   "zsh",
		Project: rustCtx,
		Limit:   5,
	}, nil)
	if len(cands) == 0 || cands[0].Command != "cargo test" {
		t.Fatalf("expected cargo test for Rust project, got %#v", cands)
	}

	bunCtx := project.Context{
		CWD:            "/Users/dev/web-app",
		ProjectTypes:   []string{"node"},
		PackageManager: "bun",
	}
	devCands := engine.Predict(Request{
		Query:   "启动项目",
		Shell:   "zsh",
		Project: bunCtx,
		Limit:   5,
	}, nil)
	if len(devCands) == 0 || devCands[0].Command != "bun run dev" {
		t.Fatalf("expected bun run dev for Bun project, got %#v", devCands)
	}
}

func TestUnixDangerousCommandsKeepDangerRisk(t *testing.T) {
	dangerCommands := []string{
		"diskutil eraseDisk APFS Untitled /dev/disk2",
		"sudo dd if=/dev/zero of=/dev/sda bs=4M",
		"sudo mkfs.ext4 /dev/sdb1",
		"sudo shutdown -h now",
		"sudo reboot",
		"kill -9 -1",
		"rm -rf /tmp/something",
	}
	for _, cmd := range dangerCommands {
		if got := riskLevel(cmd); got != "danger" {
			t.Fatalf("expected %q to be risk=danger, got %q", cmd, got)
		}
	}

	cautionCommands := []string{
		"sudo systemctl restart nginx",
		"brew services stop postgresql",
		"kill -9 12345",
		"pkill node",
		"cargo run",
	}
	for _, cmd := range cautionCommands {
		if got := riskLevel(cmd); got != "caution" {
			t.Fatalf("expected %q to be risk=caution, got %q", cmd, got)
		}
	}

	// Ensure fish shell is treated as POSIX-compatible (no PowerShell cmdlets leaked).
	engine := &Predictor{builtins: builtinsForPlatform("linux", PkgManagerApt)}
	cands := engine.Predict(Request{
		Query: "list files",
		Shell: "fish",
		Limit: 5,
	}, []history.Entry{{Command: "ls -la", Count: 5}})
	for _, c := range cands {
		if strings.HasPrefix(c.Command, "Get-") {
			t.Fatalf("fish shell must not return PowerShell cmdlets, got %q", c.Command)
		}
	}
}
