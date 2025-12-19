package reporter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

// Options contains configuration for the reporter
type Options struct {
	Format  string // text, json, csv
	Output  string // file path or empty for stdout
	Verbose bool
}

// Reporter generates reports of duplicate files
type Reporter struct {
	opts Options
}

// New creates a new Reporter
func New(opts Options) *Reporter {
	return &Reporter{opts: opts}
}

// DuplicateReport represents a report of duplicate files
type DuplicateReport struct {
	Hash  string   `json:"hash"`
	Files []string `json:"files"`
	Size  int64    `json:"size"`
	Count int      `json:"count"`
}

// Generate generates a report of duplicate files
func (r *Reporter) Generate(duplicates map[string][]string) error {
	// Convert to sorted report entries
	var reports []DuplicateReport
	for hash, files := range duplicates {
		if len(files) < 2 {
			continue
		}

		// Get file size
		var size int64
		if info, err := os.Stat(files[0]); err == nil {
			size = info.Size()
		}

		reports = append(reports, DuplicateReport{
			Hash:  hash,
			Files: files,
			Size:  size,
			Count: len(files),
		})
	}

	// Sort by count (most duplicates first)
	sort.Slice(reports, func(i, j int) bool {
		return reports[i].Count > reports[j].Count
	})

	// Generate report based on format
	switch r.opts.Format {
	case "json":
		return r.generateJSON(reports)
	case "csv":
		return r.generateCSV(reports)
	default:
		return r.generateText(reports)
	}
}

// generateText generates a text report
func (r *Reporter) generateText(reports []DuplicateReport) error {
	output := os.Stdout
	if r.opts.Output != "" {
		file, err := os.Create(r.opts.Output)
		if err != nil {
			return fmt.Errorf("cannot create output file: %w", err)
		}
		defer file.Close()
		output = file
	}

	totalGroups := len(reports)
	totalFiles := 0
	totalWasted := int64(0)

	fmt.Fprintln(output, "=== Duplicate Files Report ===")
	fmt.Fprintln(output)

	for i, report := range reports {
		hashPreview := report.Hash
		if len(report.Hash) > 16 {
			hashPreview = report.Hash[:16] + "..."
		}
		fmt.Fprintf(output, "Group %d (Hash: %s):\n", i+1, hashPreview)
		fmt.Fprintf(output, "  Count: %d files\n", report.Count)
		fmt.Fprintf(output, "  Size: %s per file\n", formatBytes(report.Size))
		fmt.Fprintf(output, "  Wasted space: %s\n", formatBytes(report.Size*int64(report.Count-1)))
		fmt.Fprintln(output, "  Files:")
		
		for _, file := range report.Files {
			info, err := os.Stat(file)
			modTime := "unknown"
			if err == nil && info != nil {
				modTime = info.ModTime().Format("2006-01-02 15:04:05")
			}
			fmt.Fprintf(output, "    - %s (modified: %s)\n", file, modTime)
		}
		fmt.Fprintln(output)

		totalFiles += report.Count
		totalWasted += report.Size * int64(report.Count-1)
	}

	fmt.Fprintln(output, "=== Summary ===")
	fmt.Fprintf(output, "Total duplicate groups: %d\n", totalGroups)
	fmt.Fprintf(output, "Total duplicate files: %d\n", totalFiles)
	fmt.Fprintf(output, "Total wasted space: %s\n", formatBytes(totalWasted))

	return nil
}

// generateJSON generates a JSON report
func (r *Reporter) generateJSON(reports []DuplicateReport) error {
	output := os.Stdout
	if r.opts.Output != "" {
		file, err := os.Create(r.opts.Output)
		if err != nil {
			return fmt.Errorf("cannot create output file: %w", err)
		}
		defer file.Close()
		output = file
	}

	encoder := json.NewEncoder(output)
	encoder.SetIndent("", "  ")
	
	result := map[string]interface{}{
		"duplicates": reports,
		"summary": map[string]interface{}{
			"total_groups": len(reports),
			"total_files":  sumFiles(reports),
			"wasted_space": sumWasted(reports),
		},
	}

	return encoder.Encode(result)
}

// generateCSV generates a CSV report
func (r *Reporter) generateCSV(reports []DuplicateReport) error {
	output := os.Stdout
	if r.opts.Output != "" {
		file, err := os.Create(r.opts.Output)
		if err != nil {
			return fmt.Errorf("cannot create output file: %w", err)
		}
		defer file.Close()
		output = file
	}

	writer := csv.NewWriter(output)
	defer writer.Flush()

	// Write header
	if err := writer.Write([]string{"Group", "Hash", "File", "Size", "Modified"}); err != nil {
		return err
	}

	// Write data
	for i, report := range reports {
		groupID := fmt.Sprintf("%d", i+1)
		hashPrefix := report.Hash
		if len(report.Hash) > 16 {
			hashPrefix = report.Hash[:16] + "..."
		}
		
		for _, file := range report.Files {
			info, _ := os.Stat(file)
			modTime := ""
			if info != nil {
				modTime = info.ModTime().Format("2006-01-02 15:04:05")
			}
			
			if err := writer.Write([]string{
				groupID,
				hashPrefix,
				file,
				fmt.Sprintf("%d", report.Size),
				modTime,
			}); err != nil {
				return err
			}
		}
	}

	return nil
}

func sumFiles(reports []DuplicateReport) int {
	total := 0
	for _, r := range reports {
		total += r.Count
	}
	return total
}

func sumWasted(reports []DuplicateReport) int64 {
	var total int64
	for _, r := range reports {
		total += r.Size * int64(r.Count-1)
	}
	return total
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
