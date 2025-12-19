#!/bin/bash
# Example usage scripts for go-smart-deduper

echo "=== go-smart-deduper Examples ==="
echo ""

# Example 1: Basic usage
echo "1. Basic duplicate detection in current directory:"
echo "   go-smart-deduper"
echo ""

# Example 2: Scan specific directories
echo "2. Scan specific directories:"
echo "   go-smart-deduper /home/user/Documents /home/user/Downloads"
echo ""

# Example 3: With filters
echo "3. Find duplicates larger than 1MB, excluding temp files:"
echo "   go-smart-deduper --min-size 1048576 --exclude '*.tmp' --exclude '*.log'"
echo ""

# Example 4: Generate JSON report
echo "4. Generate JSON report:"
echo "   go-smart-deduper --format json --output duplicates.json"
echo ""

# Example 5: Dry-run deletion
echo "5. Preview automatic deletion (dry-run):"
echo "   go-smart-deduper --delete --dry-run"
echo ""

# Example 6: Interactive deletion
echo "6. Interactive deletion mode:"
echo "   go-smart-deduper --interactive"
echo ""

# Example 7: Hard-link duplicates
echo "7. Replace duplicates with hard links:"
echo "   go-smart-deduper --hard-link"
echo ""

# Example 8: TUI mode
echo "8. Launch Terminal UI:"
echo "   go-smart-deduper --tui"
echo ""

# Example 9: Verbose with CSV output
echo "9. Verbose scan with CSV output:"
echo "   go-smart-deduper -v --format csv --output report.csv"
echo ""

# Example 10: Complex scenario
echo "10. Complex scenario (photos, min 100KB, 8 workers):"
echo "    go-smart-deduper ~/Photos --min-size 102400 --workers 8 --format json -v"
echo ""
