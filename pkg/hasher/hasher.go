package hasher

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

// Hasher provides file hashing functionality
type Hasher struct {
	bufferSize int
}

// New creates a new Hasher
func New() *Hasher {
	return &Hasher{
		bufferSize: 64 * 1024, // 64KB buffer
	}
}

// HashFile computes SHA-256 hash of a file
func (h *Hasher) HashFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("cannot open file: %w", err)
	}
	defer file.Close()

	hasher := sha256.New()
	buffer := make([]byte, h.bufferSize)

	for {
		n, err := file.Read(buffer)
		if n > 0 {
			hasher.Write(buffer[:n])
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("error reading file: %w", err)
		}
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// HashFilePartial computes hash of first chunk of file (for quick comparison)
func (h *Hasher) HashFilePartial(path string, size int) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("cannot open file: %w", err)
	}
	defer file.Close()

	hasher := sha256.New()
	buffer := make([]byte, size)

	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("error reading file: %w", err)
	}

	hasher.Write(buffer[:n])
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// FuzzyHasher provides fuzzy hashing functionality (ssdeep-style)
type FuzzyHasher struct {
	blockSize int
}

// NewFuzzyHasher creates a new FuzzyHasher
func NewFuzzyHasher() *FuzzyHasher {
	return &FuzzyHasher{
		blockSize: 4096,
	}
}

// HashFile computes a simple fuzzy hash of a file
// This is a simplified implementation - not a full ssdeep implementation
func (fh *FuzzyHasher) HashFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("cannot open file: %w", err)
	}
	defer file.Close()

	// Read file in blocks and compute rolling hash
	buffer := make([]byte, fh.blockSize)
	var hashes []byte

	for {
		n, err := file.Read(buffer)
		if n > 0 {
			// Simple rolling hash
			blockHash := simpleHash(buffer[:n])
			hashes = append(hashes, blockHash)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("error reading file: %w", err)
		}
	}

	// Convert to hex string
	return hex.EncodeToString(hashes), nil
}

// simpleHash computes a simple hash of a byte slice
func simpleHash(data []byte) byte {
	var hash byte
	for _, b := range data {
		hash ^= b
	}
	return hash
}

// FuzzyCompare compares two fuzzy hashes and returns similarity score (0-100)
func FuzzyCompare(hash1, hash2 string) int {
	if hash1 == hash2 {
		return 100
	}

	// Decode hashes
	b1, err1 := hex.DecodeString(hash1)
	b2, err2 := hex.DecodeString(hash2)
	if err1 != nil || err2 != nil {
		return 0
	}

	// Compare byte by byte
	minLen := len(b1)
	if len(b2) < minLen {
		minLen = len(b2)
	}

	if minLen == 0 {
		return 0
	}

	matches := 0
	for i := 0; i < minLen; i++ {
		if b1[i] == b2[i] {
			matches++
		}
	}

	// Calculate similarity percentage
	maxLen := len(b1)
	if len(b2) > maxLen {
		maxLen = len(b2)
	}

	return (matches * 100) / maxLen
}
