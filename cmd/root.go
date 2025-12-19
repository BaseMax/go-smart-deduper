package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BaseMax/go-smart-deduper/pkg/deduper"
	"github.com/BaseMax/go-smart-deduper/pkg/reporter"
	"github.com/BaseMax/go-smart-deduper/pkg/scanner"
	"github.com/BaseMax/go-smart-deduper/pkg/tui"
	"github.com/spf13/cobra"
)

var (
	// Scan options
	paths          []string
	excludePatterns []string
	minSize        int64
	maxSize        int64
	followSymlinks bool
	excludeHidden  bool

	// Hash options
	useFuzzyHash bool
	workers      int

	// Action options
	dryRun        bool
	interactive   bool
	hardLink      bool
	deleteAuto    bool

	// Output options
	outputFormat  string
	outputFile    string
	verbose       bool
	
	// TUI option
	useTUI        bool
)

var rootCmd = &cobra.Command{
	Use:   "go-smart-deduper [paths...]",
	Short: "A high-performance file deduplication tool",
	Long: `go-smart-deduper scans directories and networks to find duplicate files.
Uses Go's concurrency features with goroutines and worker pools for high performance.
Supports SHA-256 hashing and optional fuzzy hashing for similarity detection.`,
	RunE: run,
}

func init() {
	// Scan flags
	rootCmd.Flags().StringSliceVarP(&paths, "path", "p", []string{"."}, "Paths to scan (can specify multiple)")
	rootCmd.Flags().StringSliceVarP(&excludePatterns, "exclude", "e", []string{}, "Exclude patterns (glob style)")
	rootCmd.Flags().Int64Var(&minSize, "min-size", 0, "Minimum file size in bytes")
	rootCmd.Flags().Int64Var(&maxSize, "max-size", 0, "Maximum file size in bytes (0 = no limit)")
	rootCmd.Flags().BoolVar(&followSymlinks, "follow-symlinks", false, "Follow symbolic links")
	rootCmd.Flags().BoolVar(&excludeHidden, "exclude-hidden", true, "Exclude hidden files and directories")

	// Hash flags
	rootCmd.Flags().BoolVar(&useFuzzyHash, "fuzzy", false, "Use fuzzy hashing for similarity detection")
	rootCmd.Flags().IntVarP(&workers, "workers", "w", 4, "Number of worker goroutines for hashing")

	// Action flags
	rootCmd.Flags().BoolVarP(&dryRun, "dry-run", "n", false, "Don't actually delete or modify files")
	rootCmd.Flags().BoolVarP(&interactive, "interactive", "i", false, "Interactive deletion mode")
	rootCmd.Flags().BoolVar(&hardLink, "hard-link", false, "Replace duplicates with hard links")
	rootCmd.Flags().BoolVarP(&deleteAuto, "delete", "d", false, "Automatically delete duplicates (keep oldest)")

	// Output flags
	rootCmd.Flags().StringVarP(&outputFormat, "format", "f", "text", "Output format: text, json, csv")
	rootCmd.Flags().StringVarP(&outputFile, "output", "o", "", "Output file (default: stdout)")
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")
	
	// TUI flag
	rootCmd.Flags().BoolVarP(&useTUI, "tui", "t", false, "Use Terminal UI mode")
}

func Execute() error {
	return rootCmd.Execute()
}

func run(cmd *cobra.Command, args []string) error {
	// Use args as paths if provided
	if len(args) > 0 {
		paths = args
	}

	// Validate paths
	for i, p := range paths {
		absPath, err := filepath.Abs(p)
		if err != nil {
			return fmt.Errorf("invalid path %s: %w", p, err)
		}
		paths[i] = absPath
		
		info, err := os.Stat(absPath)
		if err != nil {
			return fmt.Errorf("cannot access path %s: %w", absPath, err)
		}
		if !info.IsDir() {
			return fmt.Errorf("path %s is not a directory", absPath)
		}
	}

	// Create scanner with options
	scanOpts := scanner.Options{
		ExcludePatterns: excludePatterns,
		MinSize:         minSize,
		MaxSize:         maxSize,
		FollowSymlinks:  followSymlinks,
		ExcludeHidden:   excludeHidden,
		Verbose:         verbose,
	}
	
	fileScanner := scanner.New(scanOpts)

	// Create deduper with options
	dedupOpts := deduper.Options{
		UseFuzzyHash: useFuzzyHash,
		Workers:      workers,
		Verbose:      verbose,
	}
	
	fileDupe := deduper.New(dedupOpts)

	// If TUI mode is enabled, use TUI
	if useTUI {
		tuiApp := tui.New(fileScanner, fileDupe)
		return tuiApp.Run(paths)
	}

	// Scan for files
	if verbose {
		fmt.Println("Scanning directories...")
	}
	
	files, err := fileScanner.Scan(paths)
	if err != nil {
		return fmt.Errorf("scanning failed: %w", err)
	}

	if verbose {
		fmt.Printf("Found %d files\n", len(files))
	}

	// Find duplicates
	if verbose {
		fmt.Println("Detecting duplicates...")
	}
	
	duplicates, err := fileDupe.FindDuplicates(files)
	if err != nil {
		return fmt.Errorf("duplicate detection failed: %w", err)
	}

	if len(duplicates) == 0 {
		fmt.Println("No duplicates found!")
		return nil
	}

	// Create reporter
	rep := reporter.New(reporter.Options{
		Format:  outputFormat,
		Output:  outputFile,
		Verbose: verbose,
	})

	// Generate report
	if err := rep.Generate(duplicates); err != nil {
		return fmt.Errorf("report generation failed: %w", err)
	}

	// Handle actions (delete, hard-link, interactive)
	if !dryRun {
		if interactive {
			return handleInteractive(duplicates)
		} else if deleteAuto {
			return handleAutoDelete(duplicates, verbose)
		} else if hardLink {
			return handleHardLink(duplicates, verbose)
		}
	} else {
		fmt.Println("\n[DRY RUN] No files were modified")
	}

	return nil
}

func handleInteractive(duplicates map[string][]string) error {
	fmt.Println("\n=== Interactive Deletion Mode ===")
	
	reader := bufio.NewReader(os.Stdin)
	
	for hash, files := range duplicates {
		hashPreview := hash
		if len(hash) > 16 {
			hashPreview = hash[:16] + "..."
		}
		fmt.Printf("\nDuplicate group (hash: %s):\n", hashPreview)
		for i, file := range files {
			info, err := os.Stat(file)
			modTime := "unknown"
			if err == nil && info != nil {
				modTime = info.ModTime().Format("2006-01-02 15:04:05")
			}
			fmt.Printf("  [%d] %s (modified: %s)\n", i+1, file, modTime)
		}
		
		fmt.Print("\nChoose files to delete (comma-separated numbers, 0 to skip, 'k' to keep only one): ")
		input, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("error reading input: %w", err)
		}
		input = strings.TrimSpace(input)
		
		if input == "0" || input == "" {
			continue
		}
		
		if strings.ToLower(input) == "k" {
			// Keep the oldest file (first one), delete the rest
			for i := 1; i < len(files); i++ {
				if err := os.Remove(files[i]); err != nil {
					fmt.Printf("Error deleting %s: %v\n", files[i], err)
				} else {
					fmt.Printf("Deleted: %s\n", files[i])
				}
			}
			continue
		}
		
		// Parse individual selections
		selections := strings.Split(input, ",")
		for _, sel := range selections {
			var idx int
			if _, err := fmt.Sscanf(strings.TrimSpace(sel), "%d", &idx); err == nil {
				if idx > 0 && idx <= len(files) {
					if err := os.Remove(files[idx-1]); err != nil {
						fmt.Printf("Error deleting %s: %v\n", files[idx-1], err)
					} else {
						fmt.Printf("Deleted: %s\n", files[idx-1])
					}
				}
			}
		}
	}
	
	return nil
}

func handleAutoDelete(duplicates map[string][]string, verbose bool) error {
	totalDeleted := 0
	var totalSize int64
	
	for _, files := range duplicates {
		// Keep the oldest file (first one), delete the rest
		for i := 1; i < len(files); i++ {
			info, err := os.Stat(files[i])
			if err != nil {
				continue
			}
			
			if err := os.Remove(files[i]); err != nil {
				fmt.Printf("Error deleting %s: %v\n", files[i], err)
			} else {
				totalDeleted++
				totalSize += info.Size()
				if verbose {
					fmt.Printf("Deleted: %s\n", files[i])
				}
			}
		}
	}
	
	fmt.Printf("\nDeleted %d duplicate files, freed %s\n", totalDeleted, formatBytes(totalSize))
	return nil
}

func handleHardLink(duplicates map[string][]string, verbose bool) error {
	totalLinked := 0
	var totalSize int64
	
	for _, files := range duplicates {
		if len(files) < 2 {
			continue
		}
		
		// Use first file as the original
		original := files[0]
		
		for i := 1; i < len(files); i++ {
			duplicate := files[i]
			
			info, err := os.Stat(duplicate)
			if err != nil {
				continue
			}
			
			// Remove duplicate
			if err := os.Remove(duplicate); err != nil {
				fmt.Printf("Error removing %s: %v\n", duplicate, err)
				continue
			}
			
			// Create hard link
			if err := os.Link(original, duplicate); err != nil {
				fmt.Printf("Error creating hard link %s -> %s: %v\n", duplicate, original, err)
				continue
			}
			
			totalLinked++
			totalSize += info.Size()
			if verbose {
				fmt.Printf("Linked: %s -> %s\n", duplicate, original)
			}
		}
	}
	
	fmt.Printf("\nCreated %d hard links, saved %s\n", totalLinked, formatBytes(totalSize))
	return nil
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
