package helpers

import (
	"errors"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

type StageOrchestrator struct {
	c *HelperCommon
}

func NewStageOrchestrator(c *HelperCommon) *StageOrchestrator {
	return &StageOrchestrator{
		c: c,
	}
}

func (self *StageOrchestrator) HandleStageUnstage(selectedNodes []*filetree.FileNode, workingTreeContext *context.WorkingTreeContext) error {
	self.c.Mutexes().RefreshingFilesMutex.Lock()
	defer self.c.Mutexes().RefreshingFilesMutex.Unlock()

	for _, node := range selectedNodes {
		if node.GetHasInlineMergeConflicts() {
			return self.createConflictError()
		}
	}

	normalizedNodes := self.normaliseSelectedNodes(selectedNodes)

	unstagedSelectedNodes := self.filterNodesHaveUnstagedChanges(normalizedNodes)

	if len(unstagedSelectedNodes) > 0 {
		return self.executeStage(unstagedSelectedNodes, normalizedNodes, workingTreeContext)
	}

	return self.executeUnstage(normalizedNodes, workingTreeContext)
}

func (self *StageOrchestrator) executeStage(
	unstagedNodes []*filetree.FileNode,
	allNodes []*filetree.FileNode,
	workingTreeContext *context.WorkingTreeContext,
) error {
	var extraArgs []string
	if workingTreeContext.GetStatusFilter() == filetree.DisplayTracked {
		extraArgs = []string{"-u"}
	}

	self.c.LogAction(self.c.Tr.Actions.StageFile)

	paths := self.toPaths(unstagedNodes, workingTreeContext.IsFiltering())

	rerendered := self.applyOptimisticChange(unstagedNodes, self.optimisticStage)
	if rerendered {
		self.postRefreshUpdate()
	}

	if err := self.c.Git().WorkingTree.StageFiles(paths, extraArgs); err != nil {
		return err
	}

	return nil
}

func (self *StageOrchestrator) executeUnstage(
	nodes []*filetree.FileNode,
	workingTreeContext *context.WorkingTreeContext,
) error {
	self.c.LogAction(self.c.Tr.Actions.UnstageFile)

	rerendered := self.applyOptimisticChange(nodes, self.optimisticUnstage)
	if rerendered {
		self.postRefreshUpdate()
	}

	if workingTreeContext.IsFiltering() {
		return self.unstageFilteredFiles(nodes)
	}

	trackedNodes, untrackedNodes := utils.Partition(nodes, func(node *filetree.FileNode) bool {
		return !node.IsFile() || node.GetIsTracked()
	})

	if len(untrackedNodes) > 0 {
		paths := self.toPaths(untrackedNodes, false)
		if err := self.c.Git().WorkingTree.UnstageUntrackedFiles(paths); err != nil {
			return err
		}
	}

	if len(trackedNodes) > 0 {
		paths := self.toPaths(trackedNodes, false)
		if err := self.c.Git().WorkingTree.UnstageTrackedFiles(paths); err != nil {
			return err
		}
	}

	return nil
}

func (self *StageOrchestrator) unstageFilteredFiles(nodes []*filetree.FileNode) error {
	var trackedPaths, untrackedPaths []string
	for _, node := range nodes {
		_ = node.ForEachFile(func(file *models.File) error {
			if file.Tracked || file.HasStagedChanges {
				trackedPaths = append(trackedPaths, file.Path)
			} else {
				untrackedPaths = append(untrackedPaths, file.Path)
			}
			return nil
		})
	}
	if len(untrackedPaths) > 0 {
		if err := self.c.Git().WorkingTree.UnstageUntrackedFiles(untrackedPaths); err != nil {
			return err
		}
	}
	if len(trackedPaths) > 0 {
		if err := self.c.Git().WorkingTree.UnstageTrackedFiles(trackedPaths); err != nil {
			return err
		}
	}
	return nil
}

func (self *StageOrchestrator) HandleToggleAll(workingTreeContext *context.WorkingTreeContext) error {
	self.c.Mutexes().RefreshingFilesMutex.Lock()
	defer self.c.Mutexes().RefreshingFilesMutex.Unlock()

	root := workingTreeContext.FileTreeViewModel.GetRoot()
	if root == nil {
		return nil
	}

	if root.GetHasInlineMergeConflicts() {
		return self.createConflictError()
	}

	if root.GetHasUnstagedChanges() {
		return self.executeStageAll(root, workingTreeContext)
	}

	return self.executeUnstageAll(root, workingTreeContext)
}

func (self *StageOrchestrator) executeStageAll(
	root *filetree.FileNode,
	workingTreeContext *context.WorkingTreeContext,
) error {
	self.c.LogAction(self.c.Tr.Actions.StageAllFiles)

	rerendered := self.applyOptimisticChange([]*filetree.FileNode{root}, self.optimisticStage)
	if rerendered {
		self.postRefreshUpdate()
	}

	if workingTreeContext.IsFiltering() {
		var paths []string
		_ = root.ForEachFile(func(file *models.File) error {
			paths = append(paths, file.Path)
			return nil
		})
		if err := self.c.Git().WorkingTree.StageFiles(paths, nil); err != nil {
			return err
		}
	} else {
		onlyTrackedFiles := workingTreeContext.GetStatusFilter() == filetree.DisplayTracked
		if err := self.c.Git().WorkingTree.StageAll(onlyTrackedFiles); err != nil {
			return err
		}
	}

	return nil
}

func (self *StageOrchestrator) executeUnstageAll(
	root *filetree.FileNode,
	workingTreeContext *context.WorkingTreeContext,
) error {
	self.c.LogAction(self.c.Tr.Actions.UnstageAllFiles)

	rerendered := self.applyOptimisticChange([]*filetree.FileNode{root}, self.optimisticUnstage)
	if rerendered {
		self.postRefreshUpdate()
	}

	if workingTreeContext.IsFiltering() {
		return self.unstageFilteredFiles([]*filetree.FileNode{root})
	}

	if err := self.c.Git().WorkingTree.UnstageAll(); err != nil {
		return err
	}

	return nil
}

func (self *StageOrchestrator) toPaths(nodes []*filetree.FileNode, isFiltering bool) []string {
	if isFiltering {
		var paths []string
		for _, node := range nodes {
			_ = node.ForEachFile(func(file *models.File) error {
				paths = append(paths, file.Path)
				return nil
			})
		}
		return paths
	}
	return lo.Map(nodes, func(node *filetree.FileNode, _ int) string {
		return node.GetPath()
	})
}

func (self *StageOrchestrator) normaliseSelectedNodes(selectedNodes []*filetree.FileNode) []*filetree.FileNode {
	return lo.Filter(selectedNodes, func(node *filetree.FileNode, _ int) bool {
		return !self.isDescendentOfSelectedNodes(node, selectedNodes)
	})
}

func (self *StageOrchestrator) isDescendentOfSelectedNodes(node *filetree.FileNode, selectedNodes []*filetree.FileNode) bool {
	nodePath := node.GetInternalPath()

	for _, selectedNode := range selectedNodes {
		if selectedNode.IsFile() {
			continue
		}

		selectedNodePath := selectedNode.GetInternalPath()

		if strings.HasPrefix(nodePath, selectedNodePath+"/") {
			return true
		}
	}
	return false
}

func (self *StageOrchestrator) filterNodesHaveUnstagedChanges(nodes []*filetree.FileNode) []*filetree.FileNode {
	return lo.Filter(nodes, func(node *filetree.FileNode, _ int) bool {
		return node.GetHasUnstagedChanges()
	})
}

var stageStatusMap = map[string]string{
	"??": "A ",
	" M": "M ",
	"MM": "M ",
	" D": "D ",
	" A": "A ",
	"AM": "A ",
	"MD": "D ",
}

var unstageStatusMap = map[string]string{
	"A ": "??",
	"M ": " M",
	"D ": " D",
}

func (self *StageOrchestrator) optimisticStage(file *models.File) bool {
	newShortStatus, ok := stageStatusMap[file.ShortStatus]
	if !ok {
		return false
	}

	models.SetStatusFields(file, newShortStatus)
	return true
}

func (self *StageOrchestrator) optimisticUnstage(file *models.File) bool {
	newShortStatus, ok := unstageStatusMap[file.ShortStatus]
	if !ok {
		return false
	}

	models.SetStatusFields(file, newShortStatus)
	return true
}

func (self *StageOrchestrator) applyOptimisticChange(
	nodes []*filetree.FileNode,
	optimisticChangeFn func(*models.File) bool,
) bool {
	rerender := false
	modelFiles := self.c.Model().Files

	for _, node := range nodes {
		_ = node.ForEachFile(func(f *models.File) error {
			for _, modelFile := range modelFiles {
				if modelFile.Path == f.Path {
					if optimisticChangeFn(modelFile) {
						rerender = true
					}
					break
				}
			}
			return nil
		})
	}

	return rerender
}

func (self *StageOrchestrator) postRefreshUpdate() {
	self.c.PostRefreshUpdate(self.c.Contexts().Files)
}

func (self *StageOrchestrator) createConflictError() error {
	return errors.New(self.c.Tr.ErrStageDirWithInlineMergeConflicts)
}

func (self *StageOrchestrator) TriggerAsyncRefresh() {
	self.c.Refresh(types.RefreshOptions{
		Scope: []types.RefreshableView{types.FILES},
		Mode:  types.ASYNC,
	})
}

func (self *StageOrchestrator) TriggerSyncRefresh() {
	self.c.Refresh(types.RefreshOptions{
		Scope: []types.RefreshableView{types.FILES},
		Mode:  types.SYNC,
	})
}

func (self *StageOrchestrator) HandleFocus() {
	self.c.Contexts().Files.HandleFocus(types.OnFocusOpts{})
}
