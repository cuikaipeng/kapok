package core

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// FileNode represents a file or folder entry in the workspace sidebar tree.
type FileNode struct {
	Name     string
	Path     string
	IsDir    bool
	Children []*FileNode
}

var ignoredDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	".DS_Store":    true,
	"dist":         true,
	"build":        true,
	"target":       true,
	"__pycache__":  true,
}

// ScanFolder builds a clean, depth-limited directory tree for the sidebar.
func ScanFolder(root string, maxDepth int) (*FileNode, error) {
	if maxDepth <= 0 {
		maxDepth = 4
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	node := &FileNode{
		Name:  filepath.Base(abs),
		Path:  abs,
		IsDir: info.IsDir(),
	}
	if info.IsDir() {
		node.Children = scanChildren(abs, maxDepth)
	}
	return node, nil
}

func scanChildren(dir string, depth int) []*FileNode {
	if depth <= 0 {
		return []*FileNode{}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []*FileNode{}
	}
	out := make([]*FileNode, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if ignoredDirs[name] || (strings.HasPrefix(name, ".") && name != ".gitignore" && name != ".editorconfig" && name != ".env") {
			continue
		}
		full := filepath.Join(dir, name)
		child := &FileNode{
			Name:  name,
			Path:  full,
			IsDir: e.IsDir(),
		}
		if e.IsDir() {
			child.Children = scanChildren(full, depth-1)
		}
		out = append(out, child)
	}
	slices.SortFunc(out, func(a, b *FileNode) int {
		if a.IsDir != b.IsDir {
			if a.IsDir {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return out
}
