package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/constants"
	"github.com/jesseduffield/lazygit/pkg/updates"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Runs `lazygit update` and exits.
func selfUpdate(appConfig config.AppConfigurer, cmn *common.Common) {
	message, err := runSelfUpdate(updates.NewUpdater(cmn, appConfig), appConfig.GetVersion(), cmn)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		exit(1)
	}

	fmt.Println(message)
	exit(0)
}

// runSelfUpdate installs the latest release if it is newer than the running
// lazygit, and returns the message to show when it's done. If it can't install
// the release, the error says what the user can do instead.
func runSelfUpdate(updater *updates.Updater, version string, cmn *common.Common) (string, error) {
	// In the TUI, the user can choose to replace a dev build with a release.
	// There is no menu to warn them here, so leave their build alone.
	if updater.Installation().Kind == updates.InstallKindDevBuild {
		return "", resolvedError(cmn.Tr.UpdateCommandRefusesDevBuild, map[string]string{"version": version})
	}

	newVersion, err := updater.CheckForUpdate()
	if err != nil {
		return "", resolvedError(cmn.Tr.UpdateCheckFailed, map[string]string{"error": err.Error()})
	}
	if newVersion == nil {
		return utils.ResolvePlaceholderString(
			cmn.Tr.NoUpdateAvailable, map[string]string{"currentVersion": updater.CurrentVersion().String()},
		), nil
	}

	if err := checkCanSelfUpdate(updater, cmn); err != nil {
		return "", err
	}

	fmt.Println(utils.ResolvePlaceholderString(
		cmn.Tr.InstallingUpdateStatus, map[string]string{"newVersion": newVersion.String()},
	))
	if err := updater.Install(newVersion); err != nil {
		return "", resolvedError(
			cmn.Tr.UpdateInstallFailed, map[string]string{"newVersion": newVersion.String(), "error": err.Error()},
		)
	}

	return utils.ResolvePlaceholderString(
		cmn.Tr.UpdateInstalled, map[string]string{"newVersion": newVersion.String()},
	), nil
}

// checkCanSelfUpdate returns an error that says how to update lazygit if it
// can't replace its own executable
func checkCanSelfUpdate(updater *updates.Updater, cmn *common.Common) error {
	installation := updater.Installation()

	if packageManager := installation.PackageManager(); packageManager != nil {
		return resolvedError(cmn.Tr.UpdateWithPackageManager, map[string]string{
			"packageManager": packageManager.Name,
			"command":        packageManager.UpdateCommand,
		})
	}

	if !updater.CanInstallInPlace() {
		return errors.New(cmn.Tr.UpdateFromPackageManagerOrRelease + "\n\n" + constants.Links.InstallationInstructions)
	}

	if err := updater.CheckCanInstall(); err != nil {
		cmn.Log.Infof("Can't install the update: %v", err)
		return errors.New(utils.ResolvePlaceholderString(
			cmn.Tr.UpdateFolderNotWritable,
			map[string]string{"folder": filepath.Dir(installation.ExecutablePath)},
		) + "\n\n" + constants.Links.InstallationInstructions)
	}

	return nil
}

func resolvedError(text string, placeholders map[string]string) error {
	return errors.New(utils.ResolvePlaceholderString(text, placeholders))
}
