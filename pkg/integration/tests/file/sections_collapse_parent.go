package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsCollapseParent = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, collapsing the parent directory of a file stays in its section",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("dir/file", "one\n")
		shell.Commit("one")

		shell.UpdateFileAndAdd("dir/file", "one\nstaged\n")
		shell.UpdateFile("dir/file", "one\nstaged\nunstaged\n")
		shell.CreateFile("other", "one\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ /").IsSelected(),
				Equals("  ▼ dir"),
				Equals("    M file"),
				Equals("  ? other"),
				Equals("─── Staged changes"),
				Equals("▼ dir"),
				Equals("  M file"),
			).
			SelectNextItem().
			SelectNextItem().
			SelectNextItem().
			SelectNextItem().
			SelectNextItem().
			SelectedLine(Equals("  M file")).
			Press(keys.Files.CollapseParent).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ /"),
				Equals("  ▼ dir"),
				Equals("    M file"),
				Equals("  ? other"),
				Equals("─── Staged changes"),
				Equals("▶ dir").IsSelected(),
			)
	},
})
