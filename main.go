package main

import (
	"archive/tar"
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

func main() {
	command := flag.String("cmd", "", "Command: backup, compress, upload, schedule")
	source := flag.String("source", "", "Source path")
	dest := flag.String("dest", "", "Destination path")
	file := flag.String("file", "", "File to process")
	server := flag.String("server", "", "Server address (user@host:/path)")
	format := flag.String("format", "gzip", "Compression format: gzip, tar, zip")
	threads := flag.Int("threads", 4, "Number of threads")
	verbose := flag.Bool("verbose", false, "Verbose output")

	flag.Parse()

	if *verbose {
		fmt.Println("Go-Tasker - Automation Tool")
		fmt.Println("============================")
	}

	switch *command {
	case "backup":
		if *source == "" || *dest == "" {
			fmt.Println("Error: --source and --dest are required for backup")
			os.Exit(1)
		}
		backup(*source, *dest, *threads, *verbose)
	case "compress":
		if *file == "" {
			fmt.Println("Error: --file is required for compress")
			os.Exit(1)
		}
		compress(*file, *format, *verbose)
	case "upload":
		if *file == "" || *server == "" {
			fmt.Println("Error: --file and --server are required for upload")
			os.Exit(1)
		}
		upload(*file, *server, *verbose)
	case "schedule":
		fmt.Println("Schedule functionality requires cron configuration")
	default:
		fmt.Println("Usage: go-tasker -cmd=<backup|compress|upload|schedule> [options]")
		fmt.Println("Use -h for help")
	}
}

func backup(source, dest string, threads int, verbose bool) {
	if verbose {
		fmt.Printf("🚀 Starting backup from %s to %s with %d threads\n", source, dest, threads)
	}
	
	startTime := time.Now()
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, threads)
	var totalFiles int64
	var totalSize int64
	var mu sync.Mutex
	
	err := filepath.Walk(source, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		if !info.IsDir() {
			wg.Add(1)
			semaphore <- struct{}{}
			
			go func(p string, size int64) {
				defer wg.Done()
				defer func() { <-semaphore }()
				
				relPath, _ := filepath.Rel(source, p)
				destPath := filepath.Join(dest, relPath)
				os.MkdirAll(filepath.Dir(destPath), 0755)
				
				if err := copyFile(p, destPath); err == nil {
					mu.Lock()
					totalFiles++
					totalSize += size
					mu.Unlock()
					if verbose {
						fmt.Printf("✓ Backed up: %s\n", relPath)
					}
				}
			}(path, info.Size())
		}
		return nil
	})
	
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}
	
	wg.Wait()
	duration := time.Since(startTime)
	
	fmt.Printf("\n✅ Backup completed!\n")
	fmt.Printf("   Files: %d\n", totalFiles)
	fmt.Printf("   Size: %.2f MB\n", float64(totalSize)/(1024*1024))
	fmt.Printf("   Duration: %v\n", duration)
}

func compress(filePath string, format string, verbose bool) {
	if verbose {
		fmt.Printf("🗜️  Compressing %s using %s format\n", filePath, format)
	}
	
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("❌ Error opening file: %v\n", err)
		return
	}
	defer file.Close()
	
	var outFile *os.File
	var writer io.Writer
	
	switch format {
	case "gzip":
		outFile, err = os.Create(filePath + ".gz")
		if err != nil {
			fmt.Printf("❌ Error creating archive: %v\n", err)
			return
		}
		defer outFile.Close()
		writer = gzip.NewWriter(outFile)
		defer writer.(*gzip.Writer).Close()
		
	case "tar":
		outFile, err = os.Create(filePath + ".tar.gz")
		if err != nil {
			fmt.Printf("❌ Error creating archive: %v\n", err)
			return
		}
		defer outFile.Close()
		gzWriter := gzip.NewWriter(outFile)
		defer gzWriter.Close()
		tarWriter := tar.NewWriter(gzWriter)
		defer tarWriter.Close()
		
		info, _ := file.Stat()
		header, _ := tar.FileInfoHeader(info, "")
		tarWriter.WriteHeader(header)
		writer = tarWriter
		
	default:
		fmt.Printf("❌ Unsupported format: %s\n", format)
		return
	}
	
	io.Copy(writer, file)
	
	if verbose {
		fmt.Printf("✅ Compressed to %s.%s\n", filePath, format)
	}
}

func upload(file, server string, verbose bool) {
	if verbose {
		fmt.Printf("📤 Uploading %s to %s\n", file, server)
	}
	// Implementation would use SSH/SCP
	fmt.Println("⚠️  Upload functionality requires SSH configuration")
	fmt.Println("   Use: scp", file, server)
}

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()
	
	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()
	
	_, err = io.Copy(destFile, sourceFile)
	return err
}
