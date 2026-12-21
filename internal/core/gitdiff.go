package core

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// GitHeadContent loads the committed HEAD version of filePath if it resides inside
// a Git repository. Returns ("", false) when git is unavailable or the file is untracked.
func GitHeadContent(filePath string) (string, bool) {
	if filePath == "" {
		return "", false
	}
	abs, err := filepath.Abs(filePath)
	if err != nil {
		return "", false
	}
	dir := filepath.Dir(abs)

	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()

	rootOut, err := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", false
	}
	root := strings.TrimSpace(string(rootOut))
	if root == "" {
		return "", false
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return "", false
	}
	gitRel := filepath.ToSlash(rel)
	out, err := exec.CommandContext(ctx, "git", "-C", root, "show", "HEAD:"+gitRel).Output()
	if err != nil {
		return "", false
	}
	return string(out), true
}
