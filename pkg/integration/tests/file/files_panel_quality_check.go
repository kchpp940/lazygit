package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FilesPanelQualityCheck = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Comprehensive test for files panel stage/unstage/discard/commit refresh behavior",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("mydir")
		shell.CreateFile("mydir/file1.txt", "content1")
		shell.CreateFile("mydir/file2.txt", "content2")
		shell.CreateFile("modified.txt", "original")
		shell.GitAddAll()
		shell.Commit("add mydir and files")

		shell.UpdateFile("modified.txt", "modified content")
		shell.UpdateFile("mydir/file1.txt", "modified content 1")
		shell.UpdateFile("mydir/file2.txt", "modified content 2")
		shell.CreateFile("new_untracked.txt", "new untracked")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("▼ /").IsSelected(),
				Equals("   M modified.txt"),
				Equals("  ▼ mydir"),
				Equals("     M file1.txt"),
				Equals("     M file2.txt"),
				Equals("  ?? new_untracked.txt"),
			)

		t.Views().Files().
			NavigateToLine(Contains("modified.txt")).
			PressPrimaryAction().
			Lines(
				Equals("▼ /"),
				Equals("  M  modified.txt").IsSelected(),
				Equals("  ▼ mydir"),
				Equals("     M file1.txt"),
				Equals("     M file2.txt"),
				Equals("  ?? new_untracked.txt"),
			).
			PressPrimaryAction().
			Lines(
				Equals("▼ /"),
				Equals("   M modified.txt").IsSelected(),
				Equals("  ▼ mydir"),
				Equals("     M file1.txt"),
				Equals("     M file2.txt"),
				Equals("  ?? new_untracked.txt"),
			)

		t.Views().Files().
			NavigateToLine(Contains("new_untracked.txt")).
			PressPrimaryAction().
			Lines(
				Equals("▼ /"),
				Equals("   M modified.txt"),
				Equals("  ▼ mydir"),
				Equals("     M file1.txt"),
				Equals("     M file2.txt"),
				Equals("  A  new_untracked.txt").IsSelected(),
			).
			PressPrimaryAction().
			Lines(
				Equals("▼ /"),
				Equals("   M modified.txt"),
				Equals("  ▼ mydir"),
				Equals("     M file1.txt"),
				Equals("     M file2.txt"),
				Equals("  ?? new_untracked.txt").IsSelected(),
			)

		t.Views().Files().
			NavigateToLine(Contains("file1.txt")).
			Press(keys.Universal.ToggleRangeSelect).
			NavigateToLine(Contains("file2.txt")).
			Lines(
				Equals("▼ /"),
				Equals("   M modified.txt"),
				Equals("  ▼ mydir"),
				Equals("     M file1.txt").IsSelected(),
				Equals("     M file2.txt").IsSelected(),
				Equals("  ?? new_untracked.txt"),
			).
			PressPrimaryAction().
			Lines(
				Equals("▼ /"),
				Equals("   M modified.txt"),
				Equals("  ▼ mydir"),
				Equals("    M  file1.txt").IsSelected(),
				Equals("    M  file2.txt").IsSelected(),
				Equals("  ?? new_untracked.txt"),
			).
			PressPrimaryAction().
			Lines(
				Equals("▼ /"),
				Equals("   M modified.txt"),
				Equals("  ▼ mydir"),
				Equals("     M file1.txt").IsSelected(),
				Equals("     M file2.txt").IsSelected(),
				Equals("  ?? new_untracked.txt"),
			).
			Press(keys.Universal.ToggleRangeSelect)

		t.Views().Files().
			NavigateToLine(Contains("modified.txt")).
			Press(keys.Universal.Remove)

		t.ExpectPopup().Menu().
			Title(Equals("Discard changes")).
			Select(Contains("Discard all changes")).
			Confirm()

		t.Views().Files().
			TopLines(
				Equals("▼ /"),
				Equals("  ▼ mydir"),
				Equals("     M file1.txt"),
				Equals("     M file2.txt"),
				Equals("  ?? new_untracked.txt"),
			).
			Tap(func() {
				t.FileSystem().FileContent("modified.txt", Equals("original"))
			})

		t.Views().Files().
			Press(keys.Files.CommitChanges)

		t.ExpectPopup().Confirmation().
			Title(Equals("No files staged")).
			Content(Contains("You have not staged any files")).
			Cancel()

		t.Views().Files().
			IsFocused().
			TopLines(
				Equals("▼ /"),
				Equals("  ▼ mydir"),
				Equals("     M file1.txt"),
				Equals("     M file2.txt"),
				Equals("  ?? new_untracked.txt"),
			)
	},
})
