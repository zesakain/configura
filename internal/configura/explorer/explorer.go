package explorer

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Node represents a file or directory in the Project Explorer tree.
type Node struct {
	Name     string
	Path     string
	IsDir    bool
	Expanded bool
	Depth    int
	Loaded   bool
	Children []*Node
}

// Tree manages directory browsing, filtering, and safe file operations.
type Tree struct {
	RootPath  string
	Root      *Node
	Filter    string
	Selected  int
	Scroll    int
	LastError string
}

// NewTree creates a Tree rooted at rootPath.
func NewTree(rootPath string) *Tree {
	t := &Tree{}
	_ = t.Open(rootPath)
	return t
}

// Open loads rootPath as the explorer root directory.
func (t *Tree) Open(rootPath string) error {
	if rootPath == "" {
		rootPath = "."
	}
	abs, err := filepath.Abs(rootPath)
	if err != nil {
		t.LastError = err.Error()
		return err
	}
	info, err := os.Stat(abs)
	if err != nil {
		t.LastError = err.Error()
		return err
	}
	if !info.IsDir() {
		abs = filepath.Dir(abs)
	}

	t.RootPath = abs
	t.Root = &Node{
		Name:     filepath.Base(abs),
		Path:     abs,
		IsDir:    true,
		Expanded: true,
		Depth:    0,
	}
	t.Selected = 0
	t.Scroll = 0
	t.LastError = ""
	return t.loadChildren(t.Root)
}

// Refresh reloads expanded directories in the tree.
func (t *Tree) Refresh() {
	if t.Root == nil {
		return
	}
	t.LastError = ""
	_ = t.refreshNode(t.Root)
}

func (t *Tree) refreshNode(n *Node) error {
	if !n.IsDir || !n.Expanded {
		return nil
	}
	expandedPaths := make(map[string]bool)
	for _, c := range n.Children {
		if c.IsDir && c.Expanded {
			expandedPaths[c.Path] = true
		}
	}
	if err := t.loadChildren(n); err != nil {
		return err
	}
	for _, c := range n.Children {
		if c.IsDir && expandedPaths[c.Path] {
			c.Expanded = true
			_ = t.refreshNode(c)
		}
	}
	return nil
}

func (t *Tree) loadChildren(n *Node) error {
	entries, err := os.ReadDir(n.Path)
	if err != nil {
		t.LastError = err.Error()
		return err
	}
	n.Loaded = true
	children := make([]*Node, 0, len(entries))
	for _, e := range entries {
		if e.Name() == ".git" {
			continue
		}
		children = append(children, &Node{
			Name:  e.Name(),
			Path:  filepath.Join(n.Path, e.Name()),
			IsDir: e.IsDir(),
			Depth: n.Depth + 1,
		})
	}
	sort.Slice(children, func(i, j int) bool {
		if children[i].IsDir != children[j].IsDir {
			return children[i].IsDir
		}
		return strings.ToLower(children[i].Name) < strings.ToLower(children[j].Name)
	})
	n.Children = children
	return nil
}

// VisibleNodes returns the flattened list of currently visible nodes matching Filter.
func (t *Tree) VisibleNodes() []*Node {
	if t.Root == nil {
		return nil
	}
	var out []*Node
	q := strings.ToLower(strings.TrimSpace(t.Filter))
	t.collectVisible(t.Root, q, &out)
	return out
}

func (t *Tree) collectVisible(n *Node, query string, out *[]*Node) {
	if n != t.Root {
		if query == "" || strings.Contains(strings.ToLower(n.Name), query) {
			*out = append(*out, n)
		}
	}
	if n.IsDir && (n.Expanded || query != "") {
		if !n.Loaded && n.Expanded {
			_ = t.loadChildren(n)
		}
		for _, c := range n.Children {
			t.collectVisible(c, query, out)
		}
	}
}

// ToggleExpand expands or collapses the directory at visible index idx.
func (t *Tree) ToggleExpand(idx int) error {
	nodes := t.VisibleNodes()
	if idx < 0 || idx >= len(nodes) {
		return nil
	}
	n := nodes[idx]
	if !n.IsDir {
		return nil
	}
	n.Expanded = !n.Expanded
	if n.Expanded && !n.Loaded {
		return t.loadChildren(n)
	}
	return nil
}

// TargetDir returns the directory path associated with visible index idx.
func (t *Tree) TargetDir(idx int) string {
	nodes := t.VisibleNodes()
	if idx >= 0 && idx < len(nodes) {
		if nodes[idx].IsDir {
			return nodes[idx].Path
		}
		return filepath.Dir(nodes[idx].Path)
	}
	return t.RootPath
}

// CreateFile creates an empty file inside dir without overwriting existing files.
func (t *Tree) CreateFile(dir, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.Contains(name, string(filepath.Separator)) {
		return "", errors.New("invalid file name")
	}
	target := filepath.Join(dir, name)
	if _, err := os.Stat(target); err == nil {
		return "", errors.New("file already exists: " + name)
	}
	f, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		t.LastError = err.Error()
		return "", err
	}
	_ = f.Close()
	t.Refresh()
	return target, nil
}

// CreateDir creates a directory inside dir.
func (t *Tree) CreateDir(dir, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.Contains(name, string(filepath.Separator)) {
		return "", errors.New("invalid directory name")
	}
	target := filepath.Join(dir, name)
	if err := os.Mkdir(target, 0o755); err != nil {
		t.LastError = err.Error()
		return "", err
	}
	t.Refresh()
	return target, nil
}

// Rename renames the node at visible index idx without overwriting an existing target.
func (t *Tree) Rename(idx int, newName string) (string, error) {
	newName = strings.TrimSpace(newName)
	if newName == "" || strings.Contains(newName, string(filepath.Separator)) {
		return "", errors.New("invalid name")
	}
	nodes := t.VisibleNodes()
	if idx < 0 || idx >= len(nodes) {
		return "", errors.New("no item selected")
	}
	oldPath := nodes[idx].Path
	newPath := filepath.Join(filepath.Dir(oldPath), newName)
	if _, err := os.Stat(newPath); err == nil {
		return "", errors.New("target already exists: " + newName)
	}
	if err := os.Rename(oldPath, newPath); err != nil {
		t.LastError = err.Error()
		return "", err
	}
	t.Refresh()
	return newPath, nil
}

// Delete removes the file or empty/recursive directory at visible index idx.
// Callers must obtain explicit user confirmation before invoking Delete.
func (t *Tree) Delete(idx int) error {
	nodes := t.VisibleNodes()
	if idx < 0 || idx >= len(nodes) {
		return errors.New("no item selected")
	}
	target := nodes[idx].Path
	if err := os.RemoveAll(target); err != nil {
		t.LastError = err.Error()
		return err
	}
	t.Refresh()
	return nil
}
