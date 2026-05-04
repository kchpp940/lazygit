package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DiscardAfterStageUnstage = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Discard all changes after stage/unstage cycle should restore original content",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file-tracked", "original content\n")
		shell.Commit("first commit")

		shell.UpdateFile("file-tracked", "modified content\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.FileSystem().FileContent("file-tracked", Equals("modified content\n"))

		t.Views().Files().
			Focus().
			NavigateToLine(Contains("file-tracked")).
			PressPrimaryAction().
			PressPrimaryAction().
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Discard changes")).
					Select(Contains("Discard all changes")).
					Confirm()
			})

		t.FileSystem().FileContent("file-tracked", Equals("original content\n"))
	},
})
