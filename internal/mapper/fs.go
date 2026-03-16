package mapper

import (
	"io/fs"
	"path/filepath"
	"strings"
)

var skippedDirNames = map[string]struct{}{
	".git":         {},
	"node_modules": {},
	"dist":         {},
	"build":        {},
	"target":       {},
	"venv":         {},
	".venv":        {},
}

func walkFiles(rootPath string, visitor func(path string, entry fs.DirEntry)) {
	_ = filepath.WalkDir(rootPath, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			if _, skip := skippedDirNames[entry.Name()]; skip {
				return filepath.SkipDir
			}
			return nil
		}
		visitor(path, entry)
		return nil
	})
}

func looksLikeConfig(filename string) bool {
	lower := strings.ToLower(filename)
	if strings.HasPrefix(lower, "application") || strings.HasPrefix(lower, "bootstrap") {
		return true
	}
	for _, suffix := range []string{".yaml", ".yml", ".json", ".properties", ".toml", ".env", ".conf", ".ini", ".xml"} {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	return false
}
