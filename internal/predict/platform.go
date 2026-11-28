package predict

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
)

// PackageManager identifies the active OS package manager used for package
// install/search/upgrade/uninstall templates and builtins.
type PackageManager string

const (
	PkgManagerWinget PackageManager = "winget"
	PkgManagerBrew   PackageManager = "brew"
	PkgManagerApt    PackageManager = "apt"
	PkgManagerDnf    PackageManager = "dnf"
	PkgManagerPacman PackageManager = "pacman"
	PkgManagerZypper PackageManager = "zypper"
	PkgManagerApk    PackageManager = "apk"
)

type packageManagerSpec struct {
	Manager     PackageManager
	Search      func(arg string) string
	Install     func(arg string) string
	UpgradeAll  string
	Uninstall   func(arg string) string
	Upgrade     func(arg string) string
	BaseSearch  string
	BaseInstall string
	BaseUpgrade string
	BaseRemove  string
	Label       string
}

var (
	detectedPkgManagerOnce sync.Once
	detectedPkgManager     PackageManager
)

func activePackageManager() PackageManager {
	if env := normalizePackageManager(os.Getenv("CLIAI_PACKAGE_MANAGER")); env != "" {
		return env
	}
	detectedPkgManagerOnce.Do(func() {
		detectedPkgManager = detectPackageManager(runtime.GOOS, exec.LookPath)
	})
	return detectedPkgManager
}

func normalizePackageManager(raw string) PackageManager {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "winget":
		return PkgManagerWinget
	case "brew", "homebrew":
		return PkgManagerBrew
	case "apt", "apt-get":
		return PkgManagerApt
	case "dnf", "yum":
		return PkgManagerDnf
	case "pacman":
		return PkgManagerPacman
	case "zypper":
		return PkgManagerZypper
	case "apk":
		return PkgManagerApk
	default:
		return ""
	}
}

func detectPackageManager(goos string, lookPath func(string) (string, error)) PackageManager {
	switch goos {
	case "darwin":
		return PkgManagerBrew
	case "linux":
		for _, candidate := range []struct {
			bin string
			pm  PackageManager
		}{
			{bin: "apt-get", pm: PkgManagerApt},
			{bin: "apt", pm: PkgManagerApt},
			{bin: "dnf", pm: PkgManagerDnf},
			{bin: "pacman", pm: PkgManagerPacman},
			{bin: "zypper", pm: PkgManagerZypper},
			{bin: "apk", pm: PkgManagerApk},
			{bin: "brew", pm: PkgManagerBrew},
		} {
			if lookPath != nil {
				if _, err := lookPath(candidate.bin); err == nil {
					return candidate.pm
				}
			}
		}
		return PkgManagerApt
	default:
		return PkgManagerWinget
	}
}

func packageManagerSpecFor(pm PackageManager) packageManagerSpec {
	switch pm {
	case PkgManagerBrew:
		return packageManagerSpec{
			Manager:     PkgManagerBrew,
			Search:      func(arg string) string { return "brew search " + arg },
			Install:     func(arg string) string { return "brew install " + arg },
			UpgradeAll:  "brew upgrade",
			Uninstall:   func(arg string) string { return "brew uninstall " + arg },
			Upgrade:     func(arg string) string { return "brew upgrade " + arg },
			BaseSearch:  "brew search",
			BaseInstall: "brew install",
			BaseUpgrade: "brew upgrade",
			BaseRemove:  "brew uninstall",
			Label:       "Homebrew",
		}
	case PkgManagerDnf:
		return packageManagerSpec{
			Manager:     PkgManagerDnf,
			Search:      func(arg string) string { return "dnf search " + arg },
			Install:     func(arg string) string { return "sudo dnf install " + arg },
			UpgradeAll:  "sudo dnf upgrade",
			Uninstall:   func(arg string) string { return "sudo dnf remove " + arg },
			Upgrade:     func(arg string) string { return "sudo dnf upgrade " + arg },
			BaseSearch:  "dnf search",
			BaseInstall: "sudo dnf install",
			BaseUpgrade: "sudo dnf upgrade",
			BaseRemove:  "sudo dnf remove",
			Label:       "dnf",
		}
	case PkgManagerPacman:
		return packageManagerSpec{
			Manager:     PkgManagerPacman,
			Search:      func(arg string) string { return "pacman -Ss " + arg },
			Install:     func(arg string) string { return "sudo pacman -S " + arg },
			UpgradeAll:  "sudo pacman -Syu",
			Uninstall:   func(arg string) string { return "sudo pacman -Rns " + arg },
			Upgrade:     func(arg string) string { return "sudo pacman -S " + arg },
			BaseSearch:  "pacman -Ss",
			BaseInstall: "sudo pacman -S",
			BaseUpgrade: "sudo pacman -Syu",
			BaseRemove:  "sudo pacman -Rns",
			Label:       "pacman",
		}
	case PkgManagerZypper:
		return packageManagerSpec{
			Manager:     PkgManagerZypper,
			Search:      func(arg string) string { return "zypper search " + arg },
			Install:     func(arg string) string { return "sudo zypper install " + arg },
			UpgradeAll:  "sudo zypper update",
			Uninstall:   func(arg string) string { return "sudo zypper remove " + arg },
			Upgrade:     func(arg string) string { return "sudo zypper update " + arg },
			BaseSearch:  "zypper search",
			BaseInstall: "sudo zypper install",
			BaseUpgrade: "sudo zypper update",
			BaseRemove:  "sudo zypper remove",
			Label:       "zypper",
		}
	case PkgManagerApk:
		return packageManagerSpec{
			Manager:     PkgManagerApk,
			Search:      func(arg string) string { return "apk search " + arg },
			Install:     func(arg string) string { return "sudo apk add " + arg },
			UpgradeAll:  "sudo apk upgrade",
			Uninstall:   func(arg string) string { return "sudo apk del " + arg },
			Upgrade:     func(arg string) string { return "sudo apk add --upgrade " + arg },
			BaseSearch:  "apk search",
			BaseInstall: "sudo apk add",
			BaseUpgrade: "sudo apk upgrade",
			BaseRemove:  "sudo apk del",
			Label:       "apk",
		}
	case PkgManagerApt:
		return packageManagerSpec{
			Manager:     PkgManagerApt,
			Search:      func(arg string) string { return "apt search " + arg },
			Install:     func(arg string) string { return "sudo apt install " + arg },
			UpgradeAll:  "sudo apt upgrade",
			Uninstall:   func(arg string) string { return "sudo apt remove " + arg },
			Upgrade:     func(arg string) string { return "sudo apt install --only-upgrade " + arg },
			BaseSearch:  "apt search",
			BaseInstall: "sudo apt install",
			BaseUpgrade: "sudo apt upgrade",
			BaseRemove:  "sudo apt remove",
			Label:       "apt",
		}
	default:
		return packageManagerSpec{
			Manager:     PkgManagerWinget,
			Search:      func(arg string) string { return "winget search " + arg },
			Install:     func(arg string) string { return "winget install " + arg },
			UpgradeAll:  "winget upgrade --all",
			Uninstall:   func(arg string) string { return "winget uninstall " + arg },
			Upgrade:     func(arg string) string { return "winget upgrade " + arg },
			BaseSearch:  "winget search",
			BaseInstall: "winget install",
			BaseUpgrade: "winget upgrade --all",
			BaseRemove:  "winget uninstall",
			Label:       "winget",
		}
	}
}

func packageManagerBuiltinsFor(pm PackageManager) []CommandSpec {
	spec := packageManagerSpecFor(pm)
	specs := []CommandSpec{
		{Command: spec.BaseSearch, Description: "Search for a package with " + spec.Label, Keywords: []string{"search", "find", "package", "软件", "搜索", "查找"}},
		{Command: spec.BaseInstall, Description: "Install a package with " + spec.Label, Keywords: []string{"install", "package", "app", "软件", "安装"}},
		{Command: spec.BaseUpgrade, Description: "Upgrade packages with " + spec.Label, Keywords: []string{"upgrade", "update", "升级", "更新"}},
		{Command: spec.BaseRemove, Description: "Uninstall a package with " + spec.Label, Keywords: []string{"uninstall", "remove", "卸载", "删除"}},
	}
	if pm == PkgManagerBrew {
		specs = append(specs,
			CommandSpec{Command: "brew list", Description: "List installed Homebrew formulae and casks", Keywords: []string{"brew", "installed", "packages", "已安装", "软件列表"}},
			CommandSpec{Command: "brew services list", Description: "List background services managed by Homebrew", Keywords: []string{"brew", "service", "services", "daemon", "后台服务", "服务列表"}},
			CommandSpec{Command: "brew cleanup", Description: "Remove stale Homebrew downloads and old versions", Keywords: []string{"brew", "clean", "cleanup", "cache", "清理缓存", "清理"}},
		)
	}
	if pm == PkgManagerApt {
		specs = append(specs,
			CommandSpec{Command: "sudo apt update && sudo apt upgrade", Description: "Refresh apt package index and upgrade installed packages", Keywords: []string{"apt", "update", "upgrade", "更新系统", "升级软件包"}},
			CommandSpec{Command: "sudo apt autoremove", Description: "Remove unused automatically installed packages", Keywords: []string{"apt", "clean", "autoremove", "清理依赖", "清理"}},
		)
	}
	return specs
}

func packageManagerCommandsFor(pm PackageManager, arg string) (search string, install string, upgradeAll string, uninstall string, upgrade string) {
	spec := packageManagerSpecFor(pm)
	return spec.Search(arg), spec.Install(arg), spec.UpgradeAll, spec.Uninstall(arg), spec.Upgrade(arg)
}

// ActivePackageManagerName returns the detected OS package manager identifier
// for diagnostics (e.g. `cliai selftest --json`).
func ActivePackageManagerName() string {
	return string(activePackageManager())
}
