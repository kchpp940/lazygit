package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FilesPanelFilterDirectoryStage = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Verify filtering directory only stages visible files",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("fruit")
		shell.CreateFile("fruit/apple-pie", "apple pie content\n")
		shell.CreateFile("fruit/apple-cake", "apple cake content\n")
		shell.CreateFile("fruit/banana-bread", "banana bread content\n")
		shell.CreateFile("fruit/cherry-tart", "cherry tart content\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			Focus().
			Lines(
				Equals("▼ fruit").IsSelected(),
				Equals("  ?? apple-cake"),
				Equals("  ?? apple-pie"),
				Equals("  ?? banana-bread"),
				Equals("  ?? cherry-tart"),
			).
			FilterOrSearch("apple").
			Lines(
				Equals("▼ fruit").IsSelected(),
				Equals("  ?? apple-cake"),
				Equals("  ?? apple-pie"),
			).
			PressPrimaryAction().
			Lines(
				Equals("▼ fruit").IsSelected(),
				Equals("  A  apple-cake"),
				Equals("  A  apple-pie"),
			).
			PressEscape()

		t.Views().Files().
			IsFocused().
			Lines(
				Equals("▼ fruit"),
				Equals("  A  apple-cake"),
				Equals("  A  apple-pie"),
				Equals("  ?? banana-bread"),
				Equals("  ?? cherry-tart"),
			)

		t.Views().Files().
			FilterOrSearch("banana").
			Lines(
				Equals("▼ fruit").IsSelected(),
				Equals("  ?? banana-bread"),
			).
			PressPrimaryAction().
			Lines(
				Equals("▼ fruit").IsSelected(),
				Equals("  A  banana-bread"),
			).
			PressEscape()

		t.Views().Files().
			Lines(
				Equals("▼ fruit"),
				Equals("  A  apple-cake"),
				Equals("  A  apple-pie"),
				Equals("  A  banana-bread"),
				Equals("  ?? cherry-tart"),
			)
	},
})
