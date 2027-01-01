package updates

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// InstallKind says how lazygit was installed. This decides what we can offer
// the user when there's an update.
type InstallKind int

const (
	// A build without a release version, e.g. one built from a git checkout. We
	// check for updates for these only if we know which release they are based
	// on.
	InstallKindDevBuild InstallKind = iota
	// Installed from one of our release archives. We can update it in place.
	InstallKindRelease
	InstallKindHomebrew
	InstallKindGoInstall
	InstallKindScoop
	InstallKindWinget
	InstallKindChocolatey
	// Anything else with a release version, e.g. a package of a Linux
	// distribution. We can only tell the user that there's an update.
	InstallKindOther
)

type Installation struct {
	Kind InstallKind
	// The path of the lazygit executable, with symlinks resolved, or "" if we
	// don't know it
	ExecutablePath string
}

// Folders of package managers that install our release archives unchanged.
// The build source of these is BuildSourceRelease, but we must not update them
// in place, or the package manager would report the wrong version. The last
// three are more general than what detectInstallKind looks for, so that we
// don't touch any build there either, such as a dev build in ~/go/bin.
var packageManagerFolders = []string{
	"/mise/installs/",
	"/.asdf/installs/",
	"/aquaproj-aqua/",
	"/nix/store/",
	"/snap/",
	"/cellar/",
	"/winget/",
	"/go/bin/",
}

func DetectInstallation(buildSource string, version string, executablePath string) Installation {
	kind := detectInstallKind(buildSource, version, executablePath)
	return Installation{Kind: kind, ExecutablePath: executablePath}
}

func detectInstallKind(buildSource string, version string, executablePath string) InstallKind {
	if _, err := types.ParseVersionNumber(version); err != nil {
		return InstallKindDevBuild
	}

	path := normalizePath(executablePath)

	switch {
	case strings.EqualFold(buildSource, BuildSourceHomebrew) || strings.Contains(path, "/cellar/lazygit-khanhtd36/"):
		return InstallKindHomebrew
	case buildSource == BuildSourceGoInstall:
		return InstallKindGoInstall
	case strings.Contains(path, "/scoop/apps/lazygit/"):
		return InstallKindScoop
	// For a single user, winget installs into %LOCALAPPDATA%\Microsoft\WinGet,
	// and for all users into %ProgramFiles%\WinGet
	case strings.Contains(path, "/winget/packages/khanhtd36.lazygit-khanhtd36"):
		return InstallKindWinget
	case strings.Contains(path, "/chocolatey/lib/lazygit/"):
		return InstallKindChocolatey
	// We can't update the executable in place if we don't know where it is
	case buildSource == BuildSourceRelease && executablePath != "" && !isInPackageManagerFolder(path):
		return InstallKindRelease
	default:
		return InstallKindOther
	}
}

// canBeReplaced returns whether we may replace the executable with the binary
// from one of our release archives. We may for our release archives, and for
// dev builds, unless a package manager put them into a folder of its own. We
// don't for builds made with go install: the fork can't be installed with it,
// so such a build isn't ours to replace.
func (self Installation) canBeReplaced() bool {
	switch self.Kind {
	case InstallKindRelease:
		return true
	case InstallKindDevBuild:
		return self.ExecutablePath != "" && !isInPackageManagerFolder(normalizePath(self.ExecutablePath))
	default:
		return false
	}
}

// normalizePath lets us match Windows paths on any platform, and regardless of
// how they are capitalized
func normalizePath(path string) string {
	return strings.ToLower(strings.ReplaceAll(path, `\`, "/"))
}

func isInPackageManagerFolder(path string) bool {
	// On Linux, /usr/bin belongs to the distribution's package manager
	if strings.HasPrefix(path, "/usr/bin/") {
		return true
	}

	return lo.SomeBy(packageManagerFolders, func(folder string) bool {
		return strings.Contains(path, folder)
	})
}

// PackageManager is a package manager that we know how to update lazygit with
type PackageManager struct {
	Name string
	// The command that updates lazygit
	UpdateCommand string
	// Whether it can take a few days to get a new version of lazygit after we
	// release it
	CanBeSlow bool
}

// The fork is only packaged for Homebrew and winget. The lazygit packages of
// Scoop and Chocolatey are upstream's, and go install refuses the fork's path,
// because go.mod declares upstream's module path. Offering a command for these
// would replace the fork with upstream's lazygit, or fail.
var packageManagers = map[InstallKind]PackageManager{
	InstallKindHomebrew: {Name: "Homebrew", UpdateCommand: "brew upgrade lazygit-khanhtd36", CanBeSlow: true},
	InstallKindWinget:   {Name: "winget", UpdateCommand: "winget upgrade khanhtd36.lazygit-khanhtd36", CanBeSlow: true},
}

// PackageManager returns the package manager that lazygit was installed with,
// or nil if we don't know how to update lazygit with it
func (self Installation) PackageManager() *PackageManager {
	packageManager, ok := packageManagers[self.Kind]
	if !ok {
		return nil
	}
	return &packageManager
}
