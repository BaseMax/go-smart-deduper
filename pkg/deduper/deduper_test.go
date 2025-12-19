package deduper

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BaseMax/go-smart-deduper/pkg/scanner"
)

func TestDeduper(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test files
	file1 := filepath.Join(tmpDir, "file1.txt")
	file2 := filepath.Join(tmpDir, "file2.txt")
	file3 := filepath.Join(tmpDir, "file3.txt")

	content1 := []byte("Duplicate content")
	content2 := []byte("Unique content")

	os.WriteFile(file1, content1, 0644)
	os.WriteFile(file2, content1, 0644) // Duplicate of file1
	os.WriteFile(file3, content2, 0644) // Unique

	t.Run("FindDuplicates", func(t *testing.T) {
		deduper := New(Options{Workers: 2})

		files := []scanner.FileInfo{
			{Path: file1, Size: int64(len(content1))},
			{Path: file2, Size: int64(len(content1))},
			{Path: file3, Size: int64(len(content2))},
		}

		duplicates, err := deduper.FindDuplicates(files)
		if err != nil {
			t.Fatalf("FindDuplicates failed: %v", err)
		}

		// Should find 1 duplicate group (file1 and file2)
		if len(duplicates) != 1 {
			t.Errorf("Expected 1 duplicate group, got %d", len(duplicates))
		}

		// Verify the duplicate group contains 2 files
		for _, files := range duplicates {
			if len(files) != 2 {
				t.Errorf("Expected 2 files in duplicate group, got %d", len(files))
			}
		}
	})

	t.Run("NoDuplicates", func(t *testing.T) {
		deduper := New(Options{Workers: 2})

		files := []scanner.FileInfo{
			{Path: file3, Size: int64(len(content2))},
		}

		duplicates, err := deduper.FindDuplicates(files)
		if err != nil {
			t.Fatalf("FindDuplicates failed: %v", err)
		}

		// Should find no duplicates
		if len(duplicates) != 0 {
			t.Errorf("Expected 0 duplicate groups, got %d", len(duplicates))
		}
	})

	t.Run("MultipleGroups", func(t *testing.T) {
		// Create more files for multiple groups
		file4 := filepath.Join(tmpDir, "file4.txt")
		file5 := filepath.Join(tmpDir, "file5.txt")

		content3 := []byte("Another duplicate set")
		os.WriteFile(file4, content3, 0644)
		os.WriteFile(file5, content3, 0644)

		deduper := New(Options{Workers: 2})

		files := []scanner.FileInfo{
			{Path: file1, Size: int64(len(content1))},
			{Path: file2, Size: int64(len(content1))},
			{Path: file4, Size: int64(len(content3))},
			{Path: file5, Size: int64(len(content3))},
		}

		duplicates, err := deduper.FindDuplicates(files)
		if err != nil {
			t.Fatalf("FindDuplicates failed: %v", err)
		}

		// Should find 2 duplicate groups
		if len(duplicates) != 2 {
			t.Errorf("Expected 2 duplicate groups, got %d", len(duplicates))
		}
	})
}
