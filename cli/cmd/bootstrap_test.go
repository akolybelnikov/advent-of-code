package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBootstrapCreatesGoDayDirectory(t *testing.T) {
	oldDay, oldYear, oldPath, oldLanguage, oldTemplates, oldSkip, oldForce := day, downloadYear, downloadPath, language, templatesPath, skipDownload, forceBootstrap
	t.Cleanup(func() {
		day, downloadYear, downloadPath, language, templatesPath, skipDownload, forceBootstrap = oldDay, oldYear, oldPath, oldLanguage, oldTemplates, oldSkip, oldForce
	})

	day, downloadYear = 2, 2026
	downloadPath = filepath.Join(t.TempDir(), "project")
	language, templatesPath, skipDownload, forceBootstrap = "go", "", true, false

	bootstrapCmd.Run(bootstrapCmd, nil)

	for _, name := range []string{"day02.go", "day02_test.go"} {
		if _, err := os.Stat(filepath.Join(downloadPath, "cmd", "day02", name)); err != nil {
			t.Errorf("generated file %s: %v", name, err)
		}
	}
}

func TestBootstrapPreservesExistingFiles(t *testing.T) {
	oldDay, oldYear, oldPath, oldLanguage, oldTemplates, oldSkip, oldForce := day, downloadYear, downloadPath, language, templatesPath, skipDownload, forceBootstrap
	t.Cleanup(func() {
		day, downloadYear, downloadPath, language, templatesPath, skipDownload, forceBootstrap = oldDay, oldYear, oldPath, oldLanguage, oldTemplates, oldSkip, oldForce
	})
	day, downloadYear = 2, 2026
	downloadPath = t.TempDir()
	language, templatesPath, skipDownload, forceBootstrap = "go", "", false, false
	folder := filepath.Join(downloadPath, "cmd", "day02")
	inputFolder := filepath.Join(downloadPath, "inputs")
	for _, dir := range []string{folder, inputFolder} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	solution := filepath.Join(folder, "day02.go")
	testFile := filepath.Join(folder, "day02_test.go")
	input := filepath.Join(inputFolder, "day02.txt")
	for _, name := range []string{solution, input} {
		if err := os.WriteFile(name, []byte("my work"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	bootstrapCmd.Run(bootstrapCmd, nil)
	if _, err := os.Stat(testFile); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(testFile, []byte("my work"), 0644); err != nil {
		t.Fatal(err)
	}
	bootstrapCmd.Run(bootstrapCmd, nil)
	for _, name := range []string{solution, testFile, input} {
		data, err := os.ReadFile(name)
		if err != nil || string(data) != "my work" {
			t.Fatalf("existing file changed: %s (%v)", name, err)
		}
	}
	forceBootstrap, skipDownload = true, true
	bootstrapCmd.Run(bootstrapCmd, nil)
	for _, name := range []string{solution, testFile} {
		data, err := os.ReadFile(name)
		if err != nil || string(data) == "my work" {
			t.Fatalf("force did not replace %s (%v)", name, err)
		}
	}
	data, err := os.ReadFile(input)
	if err != nil || string(data) != "my work" {
		t.Fatal("--no-download must preserve input even with --force")
	}
}
