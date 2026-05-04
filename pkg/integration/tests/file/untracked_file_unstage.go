package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var UntrackedFileUnstage = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Unstaging an untracked (A ) file should return it to untracked (??) state",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file-tracked", "original content\n")
		shell.Commit("first commit")

		shell.UpdateFile("file-tracked", "modified content\n")
		shell.GitAdd("file-tracked")

		shell.CreateFile("file-untracked", "untracked content\n")
		shell.GitAdd("file-untracked")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			Focus().
			Lines(
				Equals("▼ /").IsSelected(),
				Equals("  M  file-tracked"),
				Equals("  A  file-untracked"),
			).
			NavigateToLine(Contains("file-untracked")).
			PressPrimaryAction().
			Lines(
				Equals("▼ /"),
				Equals("  M  file-tracked"),
				Equals("  ?? file-untracked").IsSelected(),
			).
			NavigateToLine(Contains("file-tracked")).
			PressPrimaryAction().
			Lines(
				Equals("▼ /"),
				Equals("   M file-tracked").IsSelected(),
				Equals("  ?? file-untracked"),
			)

		t.FileSystem().FileContent("file-tracked", Equals("modified content\n"))
		t.FileSystem().FileContent("file-untracked", Equals("untracked content\n"))
	},
})
