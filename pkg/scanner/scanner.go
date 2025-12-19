package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FileInfo represents information about a scanned file
type FileInfo struct {
	Path    string
	Size    int64
	ModTime int64
}

// Options contains configuration for the scanner
type Options struct {
	ExcludePatterns []string
	MinSize         int64
	MaxSize         int64
	FollowSymlinks  bool
	ExcludeHidden   bool
	Verbose         bool
}

// Scanner scans directories for files
type Scanner struct {
	opts Options
}

// New creates a new Scanner with the given options
func New(opts Options) *Scanner {
	return &Scanner{opts: opts}
}

// Scan recursively scans the given paths and returns file information
func (s *Scanner) Scan(paths []string) ([]FileInfo, error) {
	var files []FileInfo
	seen := make(map[string]bool)

	for _, path := range paths {
		err := filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
			if err != nil {
				if s.opts.Verbose {
					fmt.Fprintf(os.Stderr, "Warning: cannot access %s: %v\n", filePath, err)
				}
				return nil // Continue walking
			}

			// Handle symlinks
			if info.Mode()&os.ModeSymlink != 0 {
				if !s.opts.FollowSymlinks {
					return nil
				}
				// Resolve symlink
				realPath, err := filepath.EvalSymlinks(filePath)
				if err != nil {
					if s.opts.Verbose {
						fmt.Fprintf(os.Stderr, "Warning: cannot resolve symlink %s: %v\n", filePath, err)
					}
					return nil
				}
				info, err = os.Stat(realPath)
				if err != nil {
					return nil
				}
				filePath = realPath
			}

			// Skip directories
			if info.IsDir() {
				// Check if we should exclude hidden directories
				if s.opts.ExcludeHidden && isHidden(filePath) {
					return filepath.SkipDir
				}
				return nil
			}

			// Skip if already seen (handles hard links and followed symlinks)
			absPath, err := filepath.Abs(filePath)
			if err != nil {
				return nil
			}
			if seen[absPath] {
				return nil
			}

			// Check if file should be excluded
			if s.shouldExclude(filePath, info) {
				return nil
			}

			// Add file to results
			files = append(files, FileInfo{
				Path:    absPath,
				Size:    info.Size(),
				ModTime: info.ModTime().Unix(),
			})
			seen[absPath] = true

			return nil
		})

		if err != nil {
			return nil, fmt.Errorf("error scanning %s: %w", path, err)
		}
	}

	return files, nil
}

// shouldExclude checks if a file should be excluded based on options
func (s *Scanner) shouldExclude(path string, info os.FileInfo) bool {
	// Check hidden files
	if s.opts.ExcludeHidden && isHidden(path) {
		return true
	}

	// Check size thresholds
	if s.opts.MinSize > 0 && info.Size() < s.opts.MinSize {
		return true
	}
	if s.opts.MaxSize > 0 && info.Size() > s.opts.MaxSize {
		return true
	}

	// Check exclusion patterns
	for _, pattern := range s.opts.ExcludePatterns {
		matched, err := filepath.Match(pattern, filepath.Base(path))
		if err == nil && matched {
			return true
		}
		// Also try matching full path
		matched, err = filepath.Match(pattern, path)
		if err == nil && matched {
			return true
		}
	}

	return false
}

// isHidden checks if a file or directory is hidden
func isHidden(path string) bool {
	base := filepath.Base(path)
	// Unix-style hidden files (start with .)
	if strings.HasPrefix(base, ".") && base != "." && base != ".." {
		return true
	}
	return false
}
