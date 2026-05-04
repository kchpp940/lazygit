package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FilesPanelInlineConflictAndStaging = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Test inline merge conflict blocks stage operation",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", "content")
		shell.Commit("initial commit")

		shell.NewBranch("first-branch")
		shell.UpdateFileAndAdd("file", "first content")
		shell.Commit("first change")

		shell.Checkout("-")
		shell.NewBranch("second-branch")
		shell.UpdateFileAndAdd("file", "second content")
		shell.Commit("second change")

		shell.Checkout("first-branch")
		shell.RunCommandExpectError([]string{"git", "merge", "--no-edit", "second-branch"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("UU file")).
			PressPrimaryAction()

		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains("inline merge conflicts")).
			Confirm()
	},
})
