package deduper

import (
	"fmt"
	"os"
	"sort"
	"sync"

	"github.com/BaseMax/go-smart-deduper/pkg/hasher"
	"github.com/BaseMax/go-smart-deduper/pkg/scanner"
)

// Options contains configuration for the deduper
type Options struct {
	UseFuzzyHash bool
	Workers      int
	Verbose      bool
}

// Deduper finds duplicate files
type Deduper struct {
	opts         Options
	hasher       *hasher.Hasher
	fuzzyHasher  *hasher.FuzzyHasher
}

// New creates a new Deduper
func New(opts Options) *Deduper {
	if opts.Workers <= 0 {
		opts.Workers = 4
	}
	
	return &Deduper{
		opts:        opts,
		hasher:      hasher.New(),
		fuzzyHasher: hasher.NewFuzzyHasher(),
	}
}

type hashResult struct {
	path string
	hash string
	err  error
}

// FindDuplicates finds duplicate files using content hashing
// Returns a map where key is hash and value is list of file paths with that hash
func (d *Deduper) FindDuplicates(files []scanner.FileInfo) (map[string][]string, error) {
	// First, group files by size (optimization: only files with same size can be duplicates)
	sizeGroups := make(map[int64][]scanner.FileInfo)
	for _, file := range files {
		sizeGroups[file.Size] = append(sizeGroups[file.Size], file)
	}

	// Filter out unique sizes (no duplicates possible)
	var candidates []scanner.FileInfo
	for size, group := range sizeGroups {
		if len(group) > 1 {
			candidates = append(candidates, group...)
			if d.opts.Verbose {
				fmt.Printf("Size %d bytes: %d files\n", size, len(group))
			}
		}
	}

	if len(candidates) == 0 {
		return make(map[string][]string), nil
	}

	if d.opts.Verbose {
		fmt.Printf("Hashing %d candidate files...\n", len(candidates))
	}

	// Hash files concurrently
	hashes := d.hashFilesConcurrent(candidates)

	// Group by hash
	duplicates := make(map[string][]string)
	for path, hash := range hashes {
		duplicates[hash] = append(duplicates[hash], path)
	}

	// Filter out unique hashes
	result := make(map[string][]string)
	for hash, paths := range duplicates {
		if len(paths) > 1 {
			// Sort by modification time (oldest first)
			sort.Slice(paths, func(i, j int) bool {
				info1, _ := os.Stat(paths[i])
				info2, _ := os.Stat(paths[j])
				return info1.ModTime().Before(info2.ModTime())
			})
			result[hash] = paths
		}
	}

	return result, nil
}

// hashFilesConcurrent hashes files using a worker pool
func (d *Deduper) hashFilesConcurrent(files []scanner.FileInfo) map[string]string {
	jobs := make(chan scanner.FileInfo, len(files))
	results := make(chan hashResult, len(files))
	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < d.opts.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for file := range jobs {
				var hash string
				var err error

				if d.opts.UseFuzzyHash {
					hash, err = d.fuzzyHasher.HashFile(file.Path)
				} else {
					hash, err = d.hasher.HashFile(file.Path)
				}

				results <- hashResult{
					path: file.Path,
					hash: hash,
					err:  err,
				}
			}
		}()
	}

	// Send jobs
	for _, file := range files {
		jobs <- file
	}
	close(jobs)

	// Wait for workers to finish and close results
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	hashMap := make(map[string]string)
	for result := range results {
		if result.err != nil {
			if d.opts.Verbose {
				fmt.Fprintf(os.Stderr, "Warning: error hashing %s: %v\n", result.path, result.err)
			}
		} else {
			hashMap[result.path] = result.hash
		}
	}

	return hashMap
}

// FindSimilar finds similar files using fuzzy hashing
func (d *Deduper) FindSimilar(files []scanner.FileInfo, threshold int) (map[string][]string, error) {
	if !d.opts.UseFuzzyHash {
		return nil, fmt.Errorf("fuzzy hashing not enabled")
	}

	// Hash all files
	hashes := d.hashFilesConcurrent(files)

	// Compare all pairs
	similar := make(map[string][]string)
	paths := make([]string, 0, len(hashes))
	for path := range hashes {
		paths = append(paths, path)
	}

	for i := 0; i < len(paths); i++ {
		for j := i + 1; j < len(paths); j++ {
			path1, path2 := paths[i], paths[j]
			hash1, hash2 := hashes[path1], hashes[path2]

			similarity := hasher.FuzzyCompare(hash1, hash2)
			if similarity >= threshold {
				key := fmt.Sprintf("similar_%d", similarity)
				similar[key] = append(similar[key], path1, path2)
			}
		}
	}

	return similar, nil
}
