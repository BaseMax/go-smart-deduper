package hasher

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHasher(t *testing.T) {
	tmpDir := t.TempDir()

	t.Run("HashFile", func(t *testing.T) {
		// Create test file
		testFile := filepath.Join(tmpDir, "test.txt")
		content := []byte("Hello, World!")
		if err := os.WriteFile(testFile, content, 0644); err != nil {
			t.Fatalf("Failed to write file: %v", err)
		}

		hasher := New()
		hash, err := hasher.HashFile(testFile)
		if err != nil {
			t.Fatalf("HashFile failed: %v", err)
		}

		// Verify hash is not empty and has expected length (SHA-256 = 64 hex chars)
		if len(hash) != 64 {
			t.Errorf("Expected hash length 64, got %d", len(hash))
		}

		// Hash the same file again - should get the same hash
		hash2, err := hasher.HashFile(testFile)
		if err != nil {
			t.Fatalf("HashFile failed: %v", err)
		}

		if hash != hash2 {
			t.Error("Same file should produce same hash")
		}
	})

	t.Run("DifferentContent", func(t *testing.T) {
		// Create two files with different content
		file1 := filepath.Join(tmpDir, "file1.txt")
		file2 := filepath.Join(tmpDir, "file2.txt")

		os.WriteFile(file1, []byte("Content A"), 0644)
		os.WriteFile(file2, []byte("Content B"), 0644)

		hasher := New()
		hash1, _ := hasher.HashFile(file1)
		hash2, _ := hasher.HashFile(file2)

		if hash1 == hash2 {
			t.Error("Different content should produce different hashes")
		}
	})

	t.Run("SameContent", func(t *testing.T) {
		// Create two files with same content
		file1 := filepath.Join(tmpDir, "same1.txt")
		file2 := filepath.Join(tmpDir, "same2.txt")

		content := []byte("Identical content")
		os.WriteFile(file1, content, 0644)
		os.WriteFile(file2, content, 0644)

		hasher := New()
		hash1, _ := hasher.HashFile(file1)
		hash2, _ := hasher.HashFile(file2)

		if hash1 != hash2 {
			t.Error("Same content should produce same hash")
		}
	})

	t.Run("HashFilePartial", func(t *testing.T) {
		testFile := filepath.Join(tmpDir, "partial.txt")
		content := []byte("This is a longer content for partial hashing test")
		os.WriteFile(testFile, content, 0644)

		hasher := New()
		hash, err := hasher.HashFilePartial(testFile, 10)
		if err != nil {
			t.Fatalf("HashFilePartial failed: %v", err)
		}

		if len(hash) != 64 {
			t.Errorf("Expected hash length 64, got %d", len(hash))
		}
	})
}

func TestFuzzyHasher(t *testing.T) {
	tmpDir := t.TempDir()

	t.Run("FuzzyHash", func(t *testing.T) {
		testFile := filepath.Join(tmpDir, "fuzzy.txt")
		content := []byte("Content for fuzzy hashing")
		os.WriteFile(testFile, content, 0644)

		hasher := NewFuzzyHasher()
		hash, err := hasher.HashFile(testFile)
		if err != nil {
			t.Fatalf("FuzzyHashFile failed: %v", err)
		}

		// Verify hash is not empty
		if hash == "" {
			t.Error("Fuzzy hash should not be empty")
		}
	})

	t.Run("FuzzyCompare", func(t *testing.T) {
		// Test identical hashes
		hash1 := "aabbccdd"
		hash2 := "aabbccdd"
		similarity := FuzzyCompare(hash1, hash2)
		if similarity != 100 {
			t.Errorf("Identical hashes should have 100%% similarity, got %d%%", similarity)
		}

		// Test different hashes
		hash3 := "11223344"
		similarity = FuzzyCompare(hash1, hash3)
		if similarity >= 100 {
			t.Errorf("Different hashes should not have 100%% similarity, got %d%%", similarity)
		}
	})
}
