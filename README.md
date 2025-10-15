# Photo Duplicate Finder

I built this tool to clean up my messy photo library. It finds duplicate and similar photos using SHA-256 hashing and perceptual hashing (aHash algorithm). Everything runs locally - no cloud services or external dependencies.

## What it does

- Finds exact duplicates using SHA-256 hashing
- Finds similar photos (resized versions, slightly edited, etc.) using perceptual hashing
- Multi-threaded so it's pretty fast
- Exports results to CSV for easy review
- 100% private - everything stays on your machine

## Installation

```bash
# Clone the repo
git clone https://github.com/Pradeep-upadhya/photo-duplicate-finder.git
cd photo-duplicate-finder

# Build it
go build finddups.go

# Run it
./finddups ~/Pictures
```

Or just run directly without building:
```bash
go run finddups.go ~/Pictures
```

## Usage

Basic usage:
```bash
./finddups /path/to/photos
```

Export to CSV:
```bash
./finddups ~/Pictures --csv duplicates.csv
```

Adjust sensitivity:
```bash
./finddups ~/Pictures --threshold 5
```

Options:
- `--csv <file>` - Save results to CSV
- `--threshold <n>` - How similar photos need to be (default: 6, lower = stricter)

## How it works

**Exact duplicates**: Uses SHA-256 to find bit-for-bit identical files. Pretty straightforward.

**Near-duplicates**: Uses aHash (Average Hash) perceptual hashing:
1. Resize image to 8x8 grayscale
2. Compare each pixel to average brightness
3. Generate 64-bit hash
4. Compare hashes using Hamming distance

The closer the Hamming distance, the more similar the images are. Works well for finding resized versions, recompressed images, or photos with minor edits.

## Threshold explained

The `--threshold` controls how picky the matching is:
- Lower (3-4): Only finds very similar images
- Default (6): Balanced - catches most resized/recompressed versions
- Higher (8-10): More aggressive, but you'll get more false positives

## Performance

Pretty fast - processes around 100-200 photos per second on my laptop. Uses all CPU cores, so it scales well. I tested it on 3000 photos and it took about 20 seconds.

## Supported formats

JPEG, PNG, GIF, BMP - basically anything the Go standard library can decode.

## Limitations

A few things to know:
- Doesn't handle EXIF rotation (most modern phones rotate the pixels anyway)
- Works best for resizing/recompression, not great for heavy edits or cropping
- Near-duplicate detection is O(n²), so really large collections (50k+ photos) will take a while

## Safety

The tool is read-only - it never modifies or deletes anything. Just reports what it finds and you decide what to do.

## Requirements

Go 1.16 or later

## License

Public domain - do whatever you want with it.
