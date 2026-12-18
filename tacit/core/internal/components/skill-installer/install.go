package skillinstaller

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Install returns the files written, including any completed before an error.
func Install(agent string) ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	for _, a := range Agents {
		if a.Name != agent {
			continue
		}
		var installed []string
		for _, target := range a.targets {
			paths, err := installInto(filepath.Join(home, target.dir, "skills"))
			installed = append(installed, paths...)
			if err != nil {
				return installed, err
			}
		}
		return installed, nil
	}
	return nil, fmt.Errorf("unknown skill agent %q", agent)
}

func installInto(skillsDir string) ([]string, error) {
	var installed []string
	err := fs.WalkDir(FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		dest := filepath.Join(skillsDir, path)
		if d.IsDir() {
			return os.MkdirAll(dest, 0755)
		}
		data, err := FS.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading embedded %s: %w", path, err)
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, data, 0644); err != nil {
			return fmt.Errorf("writing %s: %w", dest, err)
		}
		installed = append(installed, dest)
		return nil
	})
	return installed, err
}
