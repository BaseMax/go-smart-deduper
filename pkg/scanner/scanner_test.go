package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanner(t *testing.T) {
	// Create a temporary test directory
	tmpDir := t.TempDir()

	// Create test files
	testFiles := map[string]string{
		"file1.txt":        "content1",
		"file2.txt":        "content2",
		"subdir/file3.txt": "content3",
		".hidden.txt":      "hidden",
	}

	for path, content := range testFiles {
		fullPath := filepath.Join(tmpDir, path)
		dir := filepath.Dir(fullPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("Failed to create directory: %v", err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to write file: %v", err)
		}
	}

	t.Run("BasicScan", func(t *testing.T) {
		scanner := New(Options{ExcludeHidden: true})
		files, err := scanner.Scan([]string{tmpDir})
		if err != nil {
			t.Fatalf("Scan failed: %v", err)
		}

		// Should find 3 files (excluding .hidden.txt by default)
		if len(files) != 3 {
			t.Errorf("Expected 3 files, got %d", len(files))
		}
	})

	t.Run("IncludeHidden", func(t *testing.T) {
		scanner := New(Options{ExcludeHidden: false})
		files, err := scanner.Scan([]string{tmpDir})
		if err != nil {
			t.Fatalf("Scan failed: %v", err)
		}

		// Should find 4 files (including .hidden.txt)
		if len(files) != 4 {
			t.Errorf("Expected 4 files, got %d", len(files))
		}
	})

	t.Run("MinSize", func(t *testing.T) {
		scanner := New(Options{MinSize: 9})
		files, err := scanner.Scan([]string{tmpDir})
		if err != nil {
			t.Fatalf("Scan failed: %v", err)
		}

		// Should find 0 files (all are smaller than 9 bytes)
		if len(files) != 0 {
			t.Errorf("Expected 0 files, got %d", len(files))
		}
	})

	t.Run("ExcludePattern", func(t *testing.T) {
		scanner := New(Options{ExcludePatterns: []string{"file1.txt"}, ExcludeHidden: true})
		files, err := scanner.Scan([]string{tmpDir})
		if err != nil {
			t.Fatalf("Scan failed: %v", err)
		}

		// Should find 2 files (excluding file1.txt and .hidden.txt)
		if len(files) != 2 {
			t.Errorf("Expected 2 files, got %d", len(files))
		}

		// Verify file1.txt is not in results
		for _, file := range files {
			if filepath.Base(file.Path) == "file1.txt" {
				t.Error("file1.txt should be excluded")
			}
		}
	})
}
