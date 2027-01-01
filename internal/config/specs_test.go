package config

import "testing"

func TestNormalizeEpicWorkspaceRelPath(t *testing.T) {
	if got := NormalizeEpicWorkspaceRelPath("specs/157-simplify-roles-and-navigation"); got != "tasks/157-simplify-roles-and-navigation" {
		t.Fatalf("NormalizeEpicWorkspaceRelPath() = %q", got)
	}
	if got := NormalizeEpicWorkspaceRelPath("tasks/157-simplify-roles-and-navigation"); got != "tasks/157-simplify-roles-and-navigation" {
		t.Fatalf("NormalizeEpicWorkspaceRelPath() = %q", got)
	}
}
