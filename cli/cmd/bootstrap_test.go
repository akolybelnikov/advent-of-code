package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBootstrapCreatesGoDayDirectory(t *testing.T) {
	oldDay, oldYear, oldPath, oldLanguage, oldTemplates, oldSkip := day, downloadYear, downloadPath, language, templatesPath, skipDownload
	t.Cleanup(func() {
		day, downloadYear, downloadPath, language, templatesPath, skipDownload = oldDay, oldYear, oldPath, oldLanguage, oldTemplates, oldSkip
	})

	day, downloadYear = 2, 2026
	downloadPath = filepath.Join(t.TempDir(), "project")
	language, templatesPath, skipDownload = "go", "", true

	bootstrapCmd.Run(bootstrapCmd, nil)

	for _, name := range []string{"day02.go", "day02_test.go"} {
		if _, err := os.Stat(filepath.Join(downloadPath, "cmd", "day02", name)); err != nil {
			t.Errorf("generated file %s: %v", name, err)
		}
	}
}
