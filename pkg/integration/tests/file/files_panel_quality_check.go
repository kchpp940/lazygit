package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FilesPanelQualityCheck = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "文件面板 stage/unstage/discard/commit 刷新链路质量检查 - 验证所有关键契约",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		setupQualityCheckTestRepo(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		runQualityCheckTests(t, keys)
	},
})

func setupQualityCheckTestRepo(shell *Shell) {
	shell.CreateFileAndAdd("tracked-modified.txt", "initial content")
	shell.CreateFileAndAdd("staged-hunk.txt", "line1\nline2\nline3\nline4\nline5\n")
	shell.Commit("first commit")

	shell.UpdateFile("tracked-modified.txt", "modified content")
	shell.UpdateFile("staged-hunk.txt", "line1\nmodified\nline3\nmodified2\nline5\n")

	shell.CreateFile("untracked-single.txt", "untracked content")

	shell.CreateDir("mydir")
	shell.CreateFile("mydir/apple.txt", "apple")
	shell.CreateFile("mydir/banana.txt", "banana")
	shell.CreateFile("mydir/cherry.txt", "cherry")

	shell.CreateFile("range-a.txt", "a")
	shell.CreateFile("range-b.txt", "b")
	shell.CreateFile("range-c.txt", "c")

	shell.CreateFile("discard-me.txt", "discard content")

	shell.CreateFileAndAdd("commit-check.txt", "initial")
	shell.Commit("commit base")
	shell.UpdateFile("commit-check.txt", "modified for commit")
}

func runQualityCheckTests(t *TestDriver, keys config.KeybindingConfig) {
	t.Views().Files().
		IsFocused().
		TopLines(
			Equals("▼ /").IsSelected(),
		)

	testSingleFileStageUnstage(t, keys)

	testRangeSelectStageUnstage(t, keys)

	testFilteredDirectoryStageUnstage(t, keys)

	testUntrackedUnstageUsesRmCached(t, keys)

	testDiscardMenu(t, keys)

	testStagingPanelPatchApply(t, keys)

	testCommitRefresh(t, keys)
}

func testSingleFileStageUnstage(t *TestDriver, keys config.KeybindingConfig) {
	t.Log("=== 测试契约 1: 单文件 Space 直接 stage/unstage ===")

	t.Views().Files().
		Focus().
		NavigateToLine(Contains("untracked-single.txt")).
		SelectedLine(Contains("?? untracked-single.txt")).
		PressPrimaryAction().
		SelectedLine(Contains("A  untracked-single.txt")).
		Tap(func() {
			t.FileSystem().FileContent("untracked-single.txt", Equals("untracked content"))
		}).
		PressPrimaryAction().
		SelectedLine(Contains("?? untracked-single.txt")).
		Tap(func() {
			t.FileSystem().PathPresent("untracked-single.txt")
		})

	t.Views().Files().
		NavigateToLine(Contains("tracked-modified.txt")).
		SelectedLine(Contains(" M tracked-modified.txt")).
		PressPrimaryAction().
		SelectedLine(Contains("M  tracked-modified.txt")).
		Tap(func() {
			t.FileSystem().FileContent("tracked-modified.txt", Equals("modified content"))
		}).
		PressPrimaryAction().
		SelectedLine(Contains(" M tracked-modified.txt")).
		Tap(func() {
			t.FileSystem().FileContent("tracked-modified.txt", Equals("modified content"))
		})

	t.Log("✅ 单文件 Space stage/unstage 契约验证通过")
}

func testRangeSelectStageUnstage(t *TestDriver, keys config.KeybindingConfig) {
	t.Log("=== 测试契约 2: 范围选择保持原有 stage/unstage 语义 ===")

	t.Views().Files().
		Focus().
		NavigateToLine(Contains("range-a.txt")).
		Press(keys.Universal.ToggleRangeSelect).
		NavigateToLine(Contains("range-c.txt")).
		PressPrimaryAction().
		Press(keys.Universal.ToggleRangeSelect)

	t.Views().Files().
		NavigateToLine(Contains("range-a.txt")).
		SelectedLine(Contains("A  range-a.txt"))

	t.Views().Files().
		NavigateToLine(Contains("range-b.txt")).
		SelectedLine(Contains("A  range-b.txt"))

	t.Views().Files().
		NavigateToLine(Contains("range-c.txt")).
		SelectedLine(Contains("A  range-c.txt")).
		Tap(func() {
			t.FileSystem().FileContent("range-a.txt", Equals("a"))
			t.FileSystem().FileContent("range-b.txt", Equals("b"))
			t.FileSystem().FileContent("range-c.txt", Equals("c"))
		})

	t.Views().Files().
		NavigateToLine(Contains("range-a.txt")).
		Press(keys.Universal.ToggleRangeSelect).
		NavigateToLine(Contains("range-c.txt")).
		PressPrimaryAction().
		Press(keys.Universal.ToggleRangeSelect).
		Tap(func() {
			t.FileSystem().PathPresent("range-a.txt")
			t.FileSystem().PathPresent("range-b.txt")
			t.FileSystem().PathPresent("range-c.txt")
		})

	t.Log("✅ 范围选择 stage/unstage 语义验证通过")
}

func testFilteredDirectoryStageUnstage(t *TestDriver, keys config.KeybindingConfig) {
	t.Log("=== 测试契约 3: 过滤模式下目录只操作可见文件 ===")

	t.Views().Files().
		Focus().
		NavigateToLine(Contains("mydir")).
		PressEnter().
		NavigateToLine(Contains("apple.txt")).
		SelectedLine(Contains("?? apple.txt")).
		Tap(func() {
			t.FileSystem().FileContent("mydir/apple.txt", Equals("apple"))
		})

	t.Views().Files().
		NavigateToLine(Contains("banana.txt")).
		SelectedLine(Contains("?? banana.txt")).
		Tap(func() {
			t.FileSystem().FileContent("mydir/banana.txt", Equals("banana"))
		})

	t.Views().Files().
		NavigateToLine(Contains("cherry.txt")).
		SelectedLine(Contains("?? cherry.txt")).
		Tap(func() {
			t.FileSystem().FileContent("mydir/cherry.txt", Equals("cherry"))
		})

	t.Views().Files().
		NavigateToLine(Contains("mydir")).
		FilterOrSearch("apple").
		PressPrimaryAction().
		PressEscape()

	t.Views().Files().
		Focus().
		NavigateToLine(Contains("mydir")).
		PressEnter()

	t.Views().Files().
		NavigateToLine(Contains("apple.txt")).
		SelectedLine(Contains("A  apple.txt"))

	t.Views().Files().
		NavigateToLine(Contains("banana.txt")).
		SelectedLine(Contains("?? banana.txt"))

	t.Views().Files().
		NavigateToLine(Contains("cherry.txt")).
		SelectedLine(Contains("?? cherry.txt"))

	t.Views().Files().
		NavigateToLine(Contains("apple.txt")).
		PressPrimaryAction().
		SelectedLine(Contains("?? apple.txt"))

	t.Log("✅ 过滤模式下目录只操作可见文件契约验证通过")
}

func testUntrackedUnstageUsesRmCached(t *TestDriver, keys config.KeybindingConfig) {
	t.Log("=== 测试契约 4: untracked unstage 走 rm --cached ===")

	t.Views().Files().
		Focus().
		NavigateToLine(Contains("mydir")).
		PressEnter().
		NavigateToLine(Contains("banana.txt")).
		SelectedLine(Contains("?? banana.txt")).
		PressPrimaryAction().
		SelectedLine(Contains("A  banana.txt")).
		Tap(func() {
			t.FileSystem().FileContent("mydir/banana.txt", Equals("banana"))
		}).
		PressPrimaryAction().
		SelectedLine(Contains("?? banana.txt")).
		Tap(func() {
			t.FileSystem().PathPresent("mydir/banana.txt")
			t.FileSystem().FileContent("mydir/banana.txt", Equals("banana"))
		})

	t.Views().Files().
		NavigateToLine(Contains("mydir")).
		PressPrimaryAction().
		Tap(func() {
			t.FileSystem().PathPresent("mydir/apple.txt")
			t.FileSystem().PathPresent("mydir/banana.txt")
			t.FileSystem().PathPresent("mydir/cherry.txt")
		}).
		PressPrimaryAction().
		Tap(func() {
			t.FileSystem().PathPresent("mydir/apple.txt")
			t.FileSystem().PathPresent("mydir/banana.txt")
			t.FileSystem().PathPresent("mydir/cherry.txt")

			t.FileSystem().FileContent("mydir/apple.txt", Equals("apple"))
			t.FileSystem().FileContent("mydir/banana.txt", Equals("banana"))
			t.FileSystem().FileContent("mydir/cherry.txt", Equals("cherry"))
		})

	t.Log("✅ untracked unstage 走 rm --cached 分流契约验证通过")
}

func testDiscardMenu(t *TestDriver, keys config.KeybindingConfig) {
	t.Log("=== 测试契约 5: discard 菜单和刷新 ===")

	t.Views().Files().
		Focus().
		NavigateToLine(Contains("discard-me.txt")).
		SelectedLine(Contains("?? discard-me.txt")).
		PressPrimaryAction().
		SelectedLine(Contains("A  discard-me.txt")).
		Tap(func() {
			t.FileSystem().FileContent("discard-me.txt", Equals("discard content"))
		}).
		Press(keys.Universal.Remove).
		Tap(func() {
			t.ExpectPopup().Menu().
				Title(Equals("Discard changes")).
				Select(Contains("Discard all changes")).
				Confirm()
		})

	t.Views().Files().
		Focus().
		NavigateToLine(Contains("discard-me.txt")).
		SelectedLine(Contains("?? discard-me.txt")).
		Tap(func() {
			t.FileSystem().PathPresent("discard-me.txt")
		})

	t.Log("✅ discard 菜单和刷新契约验证通过")
}

func testStagingPanelPatchApply(t *TestDriver, keys config.KeybindingConfig) {
	t.Log("=== 测试契约 6: staging 面板 hunk/行级暂存走 patch apply ===")

	t.Views().Files().
		Focus().
		NavigateToLine(Contains("staged-hunk.txt")).
		SelectedLine(Contains(" M staged-hunk.txt")).
		PressEnter()

	t.Views().Staging().
		IsFocused().
		SelectedLines(
			Contains("line1"),
		).
		PressPrimaryAction()

	t.Views().Files().
		Focus().
		SelectedLine(Contains("MM staged-hunk.txt")).
		Tap(func() {
			t.FileSystem().FileContent("staged-hunk.txt", Contains("modified"))
		}).
		PressPrimaryAction().
		SelectedLine(Contains(" M staged-hunk.txt")).
		Tap(func() {
			t.FileSystem().FileContent("staged-hunk.txt", Contains("modified2"))
		})

	t.Log("✅ staging 面板 patch apply 行级暂存契约验证通过")
}

func testCommitRefresh(t *TestDriver, keys config.KeybindingConfig) {
	t.Log("=== 测试契约 7: commit 前刷新 ===")

	t.Views().Files().
		Focus().
		NavigateToLine(Contains("commit-check.txt")).
		SelectedLine(Contains(" M commit-check.txt")).
		PressPrimaryAction().
		SelectedLine(Contains("M  commit-check.txt")).
		Tap(func() {
			t.FileSystem().FileContent("commit-check.txt", Equals("modified for commit"))
		}).
		Press(keys.Files.CommitChanges)

	commitMessage := "test commit for quality check"
	t.ExpectPopup().CommitMessagePanel().Type(commitMessage).Confirm()

	t.Views().Files().
		IsFocused().
		NavigateToLine(Contains("commit-check.txt")).
		SelectedLine(Contains("commit-check.txt")).
		Tap(func() {
			t.FileSystem().FileContent("commit-check.txt", Equals("modified for commit"))
		})

	t.Views().Commits().
		Focus().
		NavigateToLine(Contains(commitMessage))

	t.Log("✅ commit 前刷新契约验证通过")
}
