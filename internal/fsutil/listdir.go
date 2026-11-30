package fsutil

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type DirEntry struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type DirListing struct {
	Current struct {
		Path  string `json:"path"`
		Label string `json:"label"`
	} `json:"current"`
	Parent      string     `json:"parent"`
	Directories []DirEntry `json:"directories"`
}

// ListDirectories lists one directory the phone may browse. path is confined
// to home and to extraRoots, which are project directories Herdr already knows
// about (workspace checkouts). A root outside home is reachable through its
// ancestors, and it is also offered as a shortcut from home so a project that
// lives under another account's home is not hidden.
func ListDirectories(path, home string, extraRoots ...string) DirListing {
	home = resolvePath(home)
	if home == "" {
		return DirListing{}
	}
	roots := cleanRoots(home, extraRoots)
	if path == "" {
		path = home
	}
	path = filepath.Clean(path)
	if !filepath.IsAbs(path) {
		path = filepath.Join(home, path)
	}
	if resolved := resolvePath(path); resolved != "" {
		path = resolved
	}
	if !navigationAllowed(path, home, roots) {
		path = home
	}

	directory, err := openDirectory(path)
	if err != nil {
		path = home
		directory, err = openDirectory(home)
	}
	if err != nil {
		return DirListing{}
	}
	defer directory.Close()

	result := DirListing{Directories: []DirEntry{}}
	result.Current.Path = path
	result.Current.Label = displayPath(path, home)

	if path != home {
		if parent := filepath.Dir(path); parent != path && navigationAllowed(parent, home, roots) {
			result.Parent = parent
		}
	}

	entries, err := directory.ReadDir(-1)
	if err != nil {
		return result
	}

	listed := make(map[string]bool, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		childPath := filepath.Join(path, name)
		resolved := resolvePath(childPath)
		if resolved == "" || !navigationAllowed(resolved, home, roots) {
			continue
		}
		info, err := os.Stat(resolved)
		if err != nil || !info.IsDir() {
			continue
		}
		result.Directories = append(result.Directories, DirEntry{Name: name, Path: childPath})
		listed[resolved] = true
	}

	// Existing workspaces outside home are shortcuts on the home listing.
	// Navigating to them through /home would expose every account's directory
	// names on the way, so keep the route direct instead.
	if path == home {
		for _, root := range roots {
			if withinOrEqual(home, root) || listed[root] {
				continue
			}
			info, err := os.Stat(root)
			if err != nil || !info.IsDir() {
				continue
			}
			result.Directories = append(result.Directories, DirEntry{Name: filepath.Base(root), Path: root})
			listed[root] = true
		}
	}

	sort.Slice(result.Directories, func(i, j int) bool {
		return strings.ToLower(result.Directories[i].Name) < strings.ToLower(result.Directories[j].Name)
	})

	return result
}

func resolvePath(path string) string {
	if path == "" {
		return ""
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return ""
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return ""
	}
	return resolved
}

func cleanRoots(home string, extraRoots []string) []string {
	roots := make([]string, 0, len(extraRoots)+1)
	seen := map[string]bool{home: true}
	for _, root := range extraRoots {
		resolved := resolvePath(root)
		if resolved == "" || resolved == string(filepath.Separator) || seen[resolved] {
			continue
		}
		seen[resolved] = true
		roots = append(roots, resolved)
	}
	return roots
}

func navigationAllowed(path, home string, roots []string) bool {
	if withinOrEqual(home, path) {
		return true
	}
	for _, root := range roots {
		// Paths under a workspace are browsable, and so are the ancestors
		// needed to reach that workspace from the root of the filesystem.
		if withinOrEqual(root, path) || withinOrEqual(path, root) {
			return true
		}
	}
	return false
}

func withinOrEqual(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)))
}

func openDirectory(path string) (*os.File, error) {
	directory, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	info, err := directory.Stat()
	if err != nil || !info.IsDir() {
		directory.Close()
		return nil, errors.New("not a directory")
	}
	return directory, nil
}

func displayPath(path, home string) string {
	if path == home {
		return "~"
	}
	if strings.HasPrefix(path, home+string(filepath.Separator)) {
		return "~/" + path[len(home)+1:]
	}
	return path
}
