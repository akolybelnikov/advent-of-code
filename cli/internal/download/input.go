package download

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func InputPath(path string, day int) string {
	return filepath.Join(path, "inputs", fmt.Sprintf("day%02d.txt", day))
}

// Input retains the explicit download command's existing overwrite behavior.
func Input(year, day int, session string, path string) error {
	return InputWithOverwrite(year, day, session, path, true)
}

func InputWithOverwrite(year, day int, session string, path string, overwrite bool) error {
	url := fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", year, day)

	destPath := InputPath(path, day)
	if !overwrite {
		if _, err := os.Lstat(destPath); err == nil {
			return &os.PathError{Op: "download", Path: destPath, Err: os.ErrExist}
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	fmt.Println(destPath)
	client := &http.Client{}
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Cookie", "session="+session)
	// Advent of Code may reject requests without a proper User-Agent — set one
	req.Header.Set("User-Agent", "aoc-cli/1.0 (+https://github.com/akolybelnikov)")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		// try to read a small snippet of the body for helpful diagnostic info
		buf := make([]byte, 1024)
		n, _ := resp.Body.Read(buf)
		snippet := strings.TrimSpace(string(buf[:n]))
		if snippet != "" {
			return fmt.Errorf("failed to download %s: %s (body: %.200s)", url, resp.Status, snippet)
		}
		return fmt.Errorf("failed to download %s: %s", url, resp.Status)
	}

	err = os.MkdirAll(filepath.Dir(destPath), 0755)
	if err != nil {
		return err
	}

	flags := os.O_WRONLY | os.O_CREATE | os.O_EXCL
	if overwrite {
		flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	}
	file, err := os.OpenFile(destPath, flags, 0644)
	if err != nil {
		return err
	}

	_, err = io.Copy(file, resp.Body)
	closeErr := file.Close()
	if err != nil {
		if !overwrite {
			_ = os.Remove(destPath)
		}
		return err
	}
	if closeErr != nil && !overwrite {
		_ = os.Remove(destPath)
	}
	return closeErr
}
