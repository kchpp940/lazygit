package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/stretchr/testify/assert"
)

func TestOptimisticStage_KnownStatuses(t *testing.T) {
	orchestrator := &StageOrchestrator{}

	testCases := []struct {
		name           string
		shortStatus    string
		expectedChange bool
		expectedStatus string
	}{
		{"untracked to added", "??", true, "A "},
		{"unstaged modified to staged", " M", true, "M "},
		{"both modified to staged", "MM", true, "M "},
		{"unstaged deleted to staged", " D", true, "D "},
		{"staged added", " A", true, "A "},
		{"added+modified", "AM", true, "A "},
		{"modified+deleted", "MD", true, "D "},
		{"unknown status", "XX", false, "XX"},
		{"already staged modified", "M ", false, "M "},
		{"already staged added", "A ", false, "A "},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			file := &models.File{ShortStatus: tc.shortStatus}
			result := orchestrator.optimisticStage(file)
			assert.Equal(t, tc.expectedChange, result, "optimisticStage return value mismatch")
			assert.Equal(t, tc.expectedStatus, file.ShortStatus, "ShortStatus mismatch")
		})
	}
}

func TestOptimisticUnstage_KnownStatuses(t *testing.T) {
	orchestrator := &StageOrchestrator{}

	testCases := []struct {
		name           string
		shortStatus    string
		expectedChange bool
		expectedStatus string
	}{
		{"staged added to untracked", "A ", true, "??"},
		{"staged modified to unstaged", "M ", true, " M"},
		{"staged deleted to unstaged", "D ", true, " D"},
		{"unknown status", "XX", false, "XX"},
		{"already unstaged modified", " M", false, " M"},
		{"already untracked", "??", false, "??"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			file := &models.File{ShortStatus: tc.shortStatus}
			result := orchestrator.optimisticUnstage(file)
			assert.Equal(t, tc.expectedChange, result, "optimisticUnstage return value mismatch")
			assert.Equal(t, tc.expectedStatus, file.ShortStatus, "ShortStatus mismatch")
		})
	}
}

func TestOptimisticStage_StatusCodeCoverage(t *testing.T) {
	expectedStageMappings := map[string]string{
		"??": "A ",
		" M": "M ",
		"MM": "M ",
		" D": "D ",
		" A": "A ",
		"AM": "A ",
		"MD": "D ",
	}

	assert.Equal(t, len(expectedStageMappings), len(stageStatusMap),
		"stageStatusMap should have exactly the expected number of entries")

	for from, to := range expectedStageMappings {
		assert.Equal(t, to, stageStatusMap[from],
			"stageStatusMap[%q] should be %q", from, to)
	}
}

func TestOptimisticUnstage_StatusCodeCoverage(t *testing.T) {
	expectedUnstageMappings := map[string]string{
		"A ": "??",
		"M ": " M",
		"D ": " D",
	}

	assert.Equal(t, len(expectedUnstageMappings), len(unstageStatusMap),
		"unstageStatusMap should have exactly the expected number of entries")

	for from, to := range expectedUnstageMappings {
		assert.Equal(t, to, unstageStatusMap[from],
			"unstageStatusMap[%q] should be %q", from, to)
	}
}

func TestApplyOptimisticChange_FindsAndUpdatesMatchingFiles(t *testing.T) {
	orchestrator := &StageOrchestrator{}

	modelFile1 := &models.File{Path: "file1", ShortStatus: " M"}
	modelFile2 := &models.File{Path: "file2", ShortStatus: "??"}
	modelFile3 := &models.File{Path: "file3", ShortStatus: "M "}

	modelFiles := []*models.File{modelFile1, modelFile2, modelFile3}

	nodeFile1 := &models.File{Path: "file1", ShortStatus: " M"}
	nodeFile2 := &models.File{Path: "file2", ShortStatus: "??"}

	nodes := []testFileNode{
		{files: []*models.File{nodeFile1}},
		{files: []*models.File{nodeFile2}},
	}

	fileNodes := make([]*testFileNode, len(nodes))
	for i := range nodes {
		fileNodes[i] = &nodes[i]
	}

	result := applyOptimisticChangeTest(
		fileNodes,
		orchestrator.optimisticStage,
		modelFiles,
	)

	assert.True(t, result, "should return true when files are updated")
	assert.Equal(t, "M ", modelFile1.ShortStatus, "file1 should be staged")
	assert.Equal(t, "A ", modelFile2.ShortStatus, "file2 should be staged")
	assert.Equal(t, "M ", modelFile3.ShortStatus, "file3 should remain unchanged")
}

func TestApplyOptimisticChange_NoMatchingFiles(t *testing.T) {
	orchestrator := &StageOrchestrator{}

	modelFile := &models.File{Path: "existing", ShortStatus: " M"}
	modelFiles := []*models.File{modelFile}

	nodeFile := &models.File{Path: "nonexistent", ShortStatus: "??"}
	nodes := []testFileNode{{files: []*models.File{nodeFile}}}

	fileNodes := make([]*testFileNode, len(nodes))
	for i := range nodes {
		fileNodes[i] = &nodes[i]
	}

	result := applyOptimisticChangeTest(
		fileNodes,
		orchestrator.optimisticStage,
		modelFiles,
	)

	assert.False(t, result, "should return false when no matching files")
	assert.Equal(t, " M", modelFile.ShortStatus, "model file should remain unchanged")
}

func TestApplyOptimisticChange_MixedMatch(t *testing.T) {
	orchestrator := &StageOrchestrator{}

	modelFile1 := &models.File{Path: "match1", ShortStatus: " M"}
	modelFile2 := &models.File{Path: "match2", ShortStatus: "??"}
	modelFile3 := &models.File{Path: "other", ShortStatus: "M "}
	modelFiles := []*models.File{modelFile1, modelFile2, modelFile3}

	nodeFile1 := &models.File{Path: "match1", ShortStatus: " M"}
	nodeFile2 := &models.File{Path: "match2", ShortStatus: "??"}
	nodeFile3 := &models.File{Path: "nonexistent", ShortStatus: " D"}
	nodes := []testFileNode{
		{files: []*models.File{nodeFile1}},
		{files: []*models.File{nodeFile2}},
		{files: []*models.File{nodeFile3}},
	}

	fileNodes := make([]*testFileNode, len(nodes))
	for i := range nodes {
		fileNodes[i] = &nodes[i]
	}

	result := applyOptimisticChangeTest(
		fileNodes,
		orchestrator.optimisticStage,
		modelFiles,
	)

	assert.True(t, result, "should return true when at least one file matches")
	assert.Equal(t, "M ", modelFile1.ShortStatus, "match1 should be staged")
	assert.Equal(t, "A ", modelFile2.ShortStatus, "match2 should be staged")
	assert.Equal(t, "M ", modelFile3.ShortStatus, "other should remain unchanged")
}

func TestFilterNodesHaveUnstagedChanges_Simple(t *testing.T) {
	nodeUnstaged := testFileNode{hasUnstaged: true}
	nodeStaged := testFileNode{hasUnstaged: false}

	nodes := []testFileNode{nodeUnstaged, nodeStaged}

	testNodes := make([]*testFileNode, len(nodes))
	for i := range nodes {
		testNodes[i] = &nodes[i]
	}

	result := filterNodesHaveUnstagedChangesTest(testNodes)

	assert.Equal(t, 1, len(result), "should return 1 unstaged node")
	assert.True(t, result[0].GetHasUnstagedChanges(), "returned node should have unstaged changes")
}

func TestFilterNodesHaveUnstagedChanges_Empty(t *testing.T) {
	orchestrator := &StageOrchestrator{}
	_ = orchestrator

	nodeStaged := testFileNode{hasUnstaged: false}
	nodes := []testFileNode{nodeStaged}

	testNodes := make([]*testFileNode, len(nodes))
	for i := range nodes {
		testNodes[i] = &nodes[i]
	}

	result := filterNodesHaveUnstagedChangesTest(testNodes)

	assert.Equal(t, 0, len(result), "should return empty when no unstaged nodes")
}

func TestFilterNodesHaveUnstagedChanges_Multiple(t *testing.T) {
	orchestrator := &StageOrchestrator{}
	_ = orchestrator

	nodeUnstaged1 := testFileNode{hasUnstaged: true}
	nodeUnstaged2 := testFileNode{hasUnstaged: true}
	nodeStaged := testFileNode{hasUnstaged: false}

	nodes := []testFileNode{nodeUnstaged1, nodeStaged, nodeUnstaged2}

	testNodes := make([]*testFileNode, len(nodes))
	for i := range nodes {
		testNodes[i] = &nodes[i]
	}

	result := filterNodesHaveUnstagedChangesTest(testNodes)

	assert.Equal(t, 2, len(result), "should return 2 unstaged nodes")
}

type testFileNode struct {
	files       []*models.File
	hasUnstaged bool
}

func (t *testFileNode) ForEachFile(cb func(*models.File) error) error {
	for _, f := range t.files {
		if err := cb(f); err != nil {
			return err
		}
	}
	return nil
}

func (t *testFileNode) GetHasUnstagedChanges() bool {
	return t.hasUnstaged
}

func applyOptimisticChangeTest(
	nodes []*testFileNode,
	optimisticChangeFn func(*models.File) bool,
	modelFiles []*models.File,
) bool {
	rerender := false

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

func filterNodesHaveUnstagedChangesTest(nodes []*testFileNode) []*testFileNode {
	return filter(nodes, func(node *testFileNode) bool {
		return node.GetHasUnstagedChanges()
	})
}

func filter[T any](slice []T, predicate func(T) bool) []T {
	result := make([]T, 0, len(slice))
	for _, item := range slice {
		if predicate(item) {
			result = append(result, item)
		}
	}
	return result
}
