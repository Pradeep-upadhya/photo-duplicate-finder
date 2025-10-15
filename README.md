# Photo Duplicate Finder

A fast, private duplicate photo finder written in Go. Uses cryptographic hashing for exact duplicates and perceptual hashing (aHash) for near-duplicates. No external dependencies, no cloud services, completely private.

## Features

- **Exact Duplicate Detection** - Finds bit-for-bit identical files using SHA-256
- **Near-Duplicate Detection** - Finds visually similar photos (resized, recompressed, minor edits) using perceptual hashing
- **Fast & Concurrent** - Multi-threaded processing using all CPU cores
- **Private** - All processing happens locally, no data leaves your machine
- **No Dependencies** - Uses only Go standard library
- **CSV Export** - Export results for review in spreadsheet software
- **Progress Reporting** - Real-time progress updates

## Installation

### Option 1: Run directly with Go

```bash
go run finddups.go ~/Pictures
```

### Option 2: Build executable

```bash
go build finddups.go
./finddups ~/Pictures
```

## Usage

### Basic Usage

```bash
./finddups /path/to/photos
```

### With Options

```bash
# Export to CSV
./finddups ~/Pictures --csv duplicates.csv

# Adjust sensitivity threshold
./finddups ~/Pictures --threshold 5

# Combine options
./finddups ~/Pictures --csv results.csv --threshold 4
```

### Command-Line Options

- `--csv <file>` - Export results to CSV file
- `--threshold <n>` - Hamming distance threshold for near-duplicates (default: 6)

## Understanding Results

### Exact Duplicates

Files with identical SHA-256 hashes. These are bit-for-bit identical:

```
Group (hash: a1b2c3d4e5f6...): 3 files
  [1] /photos/vacation/IMG_001.jpg
  [2] /photos/backup/IMG_001.jpg
  [3] /photos/duplicates/IMG_001.jpg
```

**Action**: Safe to delete all but one copy.

### Near-Duplicates

Files with similar visual content (perceptual hash comparison):

```
Similarity: 95% (distance: 3)
  [1] /photos/IMG_001.jpg
  [2] /photos/IMG_001_resized.jpg
```

**Similarity Guidelines**:
- **95-100%** (distance 0-3): Likely same photo, resized or recompressed
- **85-94%** (distance 4-9): Very similar, check manually
- **<85%** (distance 10+): May be different scenes or heavily edited

**Action**: Review visually before deleting.

## Threshold Tuning

The `--threshold` parameter controls how similar photos need to be to match:

- **3-4** (Strict): Only very similar images, fewer false positives
- **5-6** (Balanced): Good for finding resized/recompressed versions - **Default**
- **7-10** (Loose): More matches, more false positives to review

**Example**: If you have many resized copies from different devices, try threshold 7-8.

## How It Works

### Exact Duplicate Detection

1. Computes SHA-256 hash of each file's contents
2. Groups files with identical hashes
3. Fast and 100% accurate

### Near-Duplicate Detection (aHash)

1. Decodes image to pixel data
2. Resizes to 8×8 grayscale thumbnail
3. Computes average brightness
4. Creates 64-bit hash (each bit = pixel above/below average)
5. Compares hashes using Hamming distance
6. Small distance = visually similar photos

**Why aHash?**
- Fast (milliseconds per image)
- Resistant to resizing, recompression, minor color changes
- Works without complex ML models
- Completely private (no external services)

## Supported Formats

- JPEG (.jpg, .jpeg)
- PNG (.png)
- GIF (.gif)
- BMP (.bmp)

## Performance

- Processes ~100-200 photos per second (depends on file size and disk speed)
- Uses all available CPU cores
- Memory efficient (streams file data)

**Example**: 3000 photos in ~15-30 seconds on a typical laptop.

## CSV Export Format

The CSV file contains the following columns:

- **Type**: `EXACT` or `NEAR`
- **File1**: Path to first file
- **File2**: Path to second file
- **Distance**: Hamming distance (0 for exact)
- **Group**: Group number for tracking related duplicates

## Limitations

### EXIF Orientation

The tool does not automatically handle EXIF orientation metadata. Photos that appear rotated in your photo viewer but are stored unrotated may not match as near-duplicates.

**Workaround**: Most modern cameras and phones now rotate the actual pixels, so this is less common.

### Heavy Edits

Perceptual hashing works best for:
- Resizing
- Recompression
- Minor color/brightness adjustments

It may not detect:
- Heavy cropping (>30%)
- Significant color grading
- Added filters or effects

### Comparison Speed

Near-duplicate detection compares all pairs of images (O(n²)). For very large collections (50k+ photos), this can take time. For such cases, consider processing subdirectories separately.

## Safety Features

This tool is **read-only**:
- Never modifies or deletes files
- Only reports duplicates
- You manually review and delete

## Examples

### Find all duplicates in a directory

```bash
./finddups ~/Pictures
```

### Scan with strict matching

```bash
./finddups ~/Pictures --threshold 4
```

### Export for review in Excel/Google Sheets

```bash
./finddups ~/Pictures --csv ~/Desktop/duplicates.csv
```

Then open `duplicates.csv` in your spreadsheet software, sort by similarity, and review.

## Tips for Managing Results

1. **Start with exact duplicates** - These are safe to delete immediately
2. **Review near-duplicates carefully** - Compare files side-by-side
3. **Keep highest quality** - Check file sizes, keep larger versions
4. **Check metadata** - Use `exiftool` or similar to compare dates, camera info
5. **Backup first** - Always have backups before deleting photos

## Building from Source

Requirements:
- Go 1.16 or later

```bash
# Clone or download finddups.go
go build finddups.go

# Or install to $GOPATH/bin
go install finddups.go
```

## Privacy

All processing happens locally on your machine:
- No network requests
- No cloud services
- No data collection
- No external dependencies

## License

This is free and unencumbered software released into the public domain.

## Contributing

This is a standalone tool. Feel free to modify for your needs.

## Troubleshooting

### "No image files found"

- Check that the directory path is correct
- Ensure files have standard image extensions (.jpg, .png, etc.)

### "Error processing" messages

- Some files may be corrupted or in unsupported formats
- These are skipped automatically and reported in the summary

### High memory usage

- Normal for large images
- The tool processes files in parallel using available CPU cores
- If memory is constrained, you can reduce CPU usage by modifying `numWorkers` in the code

## FAQ

**Q: Will this delete my photos?**
A: No. The tool only reports duplicates. You decide what to delete.

**Q: How accurate is near-duplicate detection?**
A: Very good for resized/recompressed versions. Less accurate for heavily edited photos.

**Q: Can I scan multiple directories?**
A: Run the tool on a parent directory containing all subdirectories.

**Q: What about RAW files (.CR2, .NEF, etc.)?**
A: Not currently supported (Go stdlib doesn't decode RAW). Exact duplicates will still be detected via SHA-256.

**Q: How do I delete duplicates after finding them?**
A: Review the output, then manually delete using your file manager or terminal. For batch deletion, consider writing a script based on the CSV export.

## Advanced Usage

### Process only subdirectories

```bash
for dir in ~/Pictures/*/; do
  echo "Processing $dir"
  ./finddups "$dir" --csv "$(basename "$dir").csv"
done
```

### Filter CSV for high similarity matches only

```bash
# Extract only matches with distance ≤ 3
awk -F',' '$4 <= 3 || $4 == "Distance" {print}' duplicates.csv > high_similarity.csv
```

## Future Enhancements

Possible additions:
- Interactive mode (choose which file to keep)
- Auto-move duplicates to review folder
- EXIF rotation handling
- dHash algorithm option
- HTML report with thumbnails

Feel free to modify the code to add these features.
