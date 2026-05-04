package filter_and_search

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var StageDirectoryWithStatusFilter = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Staging a directory with status filter only stages visible files",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("dir1")
		shell.CreateFileAndAdd("dir1/file-tracked", "original content\n")
		shell.Commit("first commit")

		shell.CreateFile("dir1/file-untracked", "untracked content\n")
		shell.UpdateFile("dir1/file-tracked", "modified content\n")

		shell.CreateFile("dir1/file-staged-only", "staged only content\n")
		shell.GitAdd("dir1/file-staged-only")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			Focus().
			Lines(
				Equals("▼ dir1").IsSelected(),
				Equals("  A  file-staged-only"),
				Equals("   M file-tracked"),
				Equals("  ?? file-untracked"),
			).
			Press(keys.Files.OpenStatusFilter).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Filtering")).
					Select(Contains("Show only unstaged files")).
					Confirm()
			}).
			Lines(
				Equals("▼ dir1").IsSelected(),
				Equals("   M file-tracked"),
				Equals("  ?? file-untracked"),
			).
			PressPrimaryAction().
			Press(keys.Files.OpenStatusFilter).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Filtering")).
					Select(Contains("No filter")).
					Confirm()
			}).
			Lines(
				Equals("▼ dir1").IsSelected(),
				Equals("  A  file-staged-only"),
				Equals("  M  file-tracked"),
				Equals("  A  file-untracked"),
			)
	},
})
