package main

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Result struct {
	Path   string
	SHA256 string
	AHash  uint64
	DHash  uint64
	Err    error
}

type Item struct {
	Path  string
	AHash uint64
	DHash uint64
}

type NearDup struct {
	Path1    string
	Path2    string
	Distance int
}

var (
	// Image extensions to process
	imageExts = map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
		".bmp":  true,
	}
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: finddups <photos-directory> [options]")
		fmt.Println("\nOptions:")
		fmt.Println("  --csv <file>     Export results to CSV file")
		fmt.Println("  --threshold <n>  Hamming distance threshold (default: 6)")
		fmt.Println("\nExample:")
		fmt.Println("  finddups ~/Pictures --csv duplicates.csv --threshold 5")
		return
	}

	root := os.Args[1]
	csvFile := ""
	threshold := 6

	// Parse options
	for i := 2; i < len(os.Args); i++ {
		switch os.Args[i] {
		case "--csv":
			if i+1 < len(os.Args) {
				csvFile = os.Args[i+1]
				i++
			}
		case "--threshold":
			if i+1 < len(os.Args) {
				fmt.Sscanf(os.Args[i+1], "%d", &threshold)
				i++
			}
		}
	}

	fmt.Printf("Scanning directory: %s\n", root)
	paths := collectFiles(root)
	fmt.Printf("Found %d image files\n\n", len(paths))

	if len(paths) == 0 {
		fmt.Println("No image files found!")
		return
	}

	// Worker pool to process images
	numWorkers := runtime.NumCPU()
	in := make(chan string, numWorkers*2)
	out := make(chan Result, numWorkers*2)

	var wg sync.WaitGroup
	var processed int64

	// Progress reporter
	done := make(chan bool)
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				p := atomic.LoadInt64(&processed)
				fmt.Printf("\rProcessing: %d/%d (%.1f%%)", p, len(paths), float64(p)*100/float64(len(paths)))
			case <-done:
				fmt.Printf("\rProcessing: %d/%d (100%%)  \n\n", len(paths), len(paths))
				return
			}
		}
	}()

	// Start workers
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range in {
				res := processFile(p)
				out <- res
				atomic.AddInt64(&processed, 1)
			}
		}()
	}

	// Send files to workers
	go func() {
		for _, p := range paths {
			in <- p
		}
		close(in)
	}()

	// Collect results
	go func() {
		wg.Wait()
		close(out)
	}()

	// Maps
	shaMap := make(map[string][]string)
	var items []Item
	var errors []Result

	for r := range out {
		if r.Err != nil {
			errors = append(errors, r)
			continue
		}
		shaMap[r.SHA256] = append(shaMap[r.SHA256], r.Path)
		items = append(items, Item{Path: r.Path, AHash: r.AHash, DHash: r.DHash})
	}

	done <- true

	// Report errors if any
	if len(errors) > 0 {
		fmt.Printf("⚠ Skipped %d files due to errors\n\n", len(errors))
	}

	// Report exact duplicates
	exactDups := make([][]string, 0)
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("EXACT DUPLICATES (identical SHA-256)")
	fmt.Println("═══════════════════════════════════════════════════════════")
	foundExact := false
	for h, list := range shaMap {
		if len(list) > 1 {
			foundExact = true
			exactDups = append(exactDups, list)
			fmt.Printf("\nGroup (hash: %s...): %d files\n", h[:12], len(list))
			for i, p := range list {
				fmt.Printf("  [%d] %s\n", i+1, p)
			}
		}
	}
	if !foundExact {
		fmt.Println("\n✓ No exact duplicates found")
	}
	fmt.Println()

	// Near-duplicates using combined aHash + dHash (pairwise compare)
	nearDups := make([]NearDup, 0)

	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Printf("NEAR-DUPLICATES (combined hash distance ≤ %d)\n", threshold)
	fmt.Println("═══════════════════════════════════════════════════════════")
	n := len(items)
	foundNear := false
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			// Use both aHash and dHash - both must be similar
			aHashDist := hamming(items[i].AHash, items[j].AHash)
			dHashDist := hamming(items[i].DHash, items[j].DHash)

			// Average the two distances for overall similarity
			avgDist := (aHashDist + dHashDist) / 2

			// Skip if average distance is 0 or 1 - these should be exact duplicates
			// If they're not in the exact duplicates list, it means the files
			// are different but perceptual hashing failed to detect it (e.g., screenshots with text differences)
			if avgDist <= 1 {
				continue
			}

			// Both hashes must be reasonably similar (reduces false positives)
			if aHashDist <= threshold && dHashDist <= threshold {
				foundNear = true
				nearDups = append(nearDups, NearDup{
					Path1:    items[i].Path,
					Path2:    items[j].Path,
					Distance: avgDist,
				})
				fmt.Printf("\nSimilarity: %d%% (aHash: %d, dHash: %d, avg: %d)\n",
					100-(avgDist*100/64), aHashDist, dHashDist, avgDist)
				fmt.Printf("  [1] %s\n", items[i].Path)
				fmt.Printf("  [2] %s\n", items[j].Path)
			}
		}
	}
	if !foundNear {
		fmt.Println("\n✓ No near-duplicates found")
	}
	fmt.Println()

	// Export to CSV if requested
	if csvFile != "" {
		err := exportCSV(csvFile, exactDups, nearDups)
		if err != nil {
			log.Printf("Error writing CSV: %v\n", err)
		} else {
			fmt.Printf("✓ Results exported to: %s\n", csvFile)
		}
	}

	// Summary
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("SUMMARY")
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Printf("Total files scanned:    %d\n", len(paths))
	fmt.Printf("Exact duplicate groups: %d\n", len(exactDups))
	fmt.Printf("Near-duplicate pairs:   %d\n", len(nearDups))
	fmt.Println()
}

// collectFiles returns image files under root (filtered by extension)
func collectFiles(root string) []string {
	var paths []string
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // ignore
		}
		if info.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if imageExts[ext] {
			paths = append(paths, path)
		}
		return nil
	})
	return paths
}

func processFile(path string) Result {
	// compute SHA-256 of file contents
	f, err := os.Open(path)
	if err != nil {
		return Result{Path: path, Err: err}
	}
	defer f.Close()

	h := sha256.New()
	_, err = io.Copy(h, f)
	if err != nil {
		return Result{Path: path, Err: err}
	}
	sum := h.Sum(nil)
	shaHex := hex.EncodeToString(sum)

	// Rewind for image decode
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		// reopen instead
		f.Close()
		f, err = os.Open(path)
		if err != nil {
			return Result{Path: path, SHA256: shaHex, Err: err}
		}
		defer f.Close()
	}

	img, _, err := image.Decode(f)
	if err != nil {
		// not a decodable image; skip
		return Result{Path: path, Err: fmt.Errorf("decode failed: %w", err)}
	}

	ah := aHash(img)
	dh := dHash(img)
	return Result{Path: path, SHA256: shaHex, AHash: ah, DHash: dh, Err: nil}
}

// aHash: resize to 8x8 grayscale, compare with average -> 64-bit hash
func aHash(img image.Image) uint64 {
	const size = 8
	// simple nearest-neighbor resize to 8x8
	b := img.Bounds()
	w := b.Dx()
	h := b.Dy()

	var pixels [size * size]float64
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			// pick sample point in source
			srcX := (x * w) / size
			srcY := (y * h) / size
			if srcX >= w {
				srcX = w - 1
			}
			if srcY >= h {
				srcY = h - 1
			}
			r, g, bcol, _ := img.At(b.Min.X+srcX, b.Min.Y+srcY).RGBA()
			// Convert to 8-bit and compute luminance
			rr := float64(r >> 8)
			gg := float64(g >> 8)
			bb := float64(bcol >> 8)
			lum := 0.299*rr + 0.587*gg + 0.114*bb
			pixels[y*size+x] = lum
		}
	}

	// average
	var sum float64
	for _, v := range pixels {
		sum += v
	}
	avg := sum / float64(size*size)

	// build 64-bit hash
	var hash uint64
	for i, v := range pixels {
		if v >= avg {
			hash |= 1 << uint(i)
		}
	}
	return hash
}

// dHash: difference hash - compares adjacent pixels for gradient detection
func dHash(img image.Image) uint64 {
	const width = 9
	const height = 8
	// Resize to 9x8 (one extra column for gradient calculation)
	b := img.Bounds()
	w := b.Dx()
	h := b.Dy()

	var pixels [height][width]float64
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			srcX := (x * w) / width
			srcY := (y * h) / height
			if srcX >= w {
				srcX = w - 1
			}
			if srcY >= h {
				srcY = h - 1
			}
			r, g, bcol, _ := img.At(b.Min.X+srcX, b.Min.Y+srcY).RGBA()
			rr := float64(r >> 8)
			gg := float64(g >> 8)
			bb := float64(bcol >> 8)
			lum := 0.299*rr + 0.587*gg + 0.114*bb
			pixels[y][x] = lum
		}
	}

	// Compare each pixel to the one on its right
	var hash uint64
	for y := 0; y < height; y++ {
		for x := 0; x < width-1; x++ {
			bitIndex := y*8 + x
			if pixels[y][x] > pixels[y][x+1] {
				hash |= 1 << uint(bitIndex)
			}
		}
	}
	return hash
}

func hamming(a, b uint64) int {
	x := a ^ b
	// popcount
	return bitsSetCount(x)
}

func bitsSetCount(x uint64) int {
	count := 0
	for x != 0 {
		x &= x - 1
		count++
	}
	return count
}

func exportCSV(filename string, exactDups [][]string, nearDups []NearDup) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	// Header
	w.Write([]string{"Type", "File1", "File2", "Distance", "Group"})

	// Exact duplicates
	for i, group := range exactDups {
		for j := 0; j < len(group); j++ {
			for k := j + 1; k < len(group); k++ {
				w.Write([]string{
					"EXACT",
					group[j],
					group[k],
					"0",
					fmt.Sprintf("%d", i+1),
				})
			}
		}
	}

	// Near duplicates
	for i, nd := range nearDups {
		w.Write([]string{
			"NEAR",
			nd.Path1,
			nd.Path2,
			fmt.Sprintf("%d", nd.Distance),
			fmt.Sprintf("%d", i+1),
		})
	}

	return nil
}
