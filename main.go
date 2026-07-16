package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

const watchFolder = "./TestDownloads"

func main() {

	// Create test folder if it doesn't exist
	if err := os.MkdirAll(watchFolder, os.ModePerm); err != nil {
		log.Fatal(err)
	}

	fmt.Println("=====================================")
	fmt.Println(" Download Organizer v0.1")
	fmt.Println("=====================================")
	fmt.Println("Watching:", watchFolder)

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()

	if err := watcher.Add(watchFolder); err != nil {
		log.Fatal(err)
	}

	for {
		select {

		case event := <-watcher.Events:

			if event.Op&fsnotify.Create == fsnotify.Create {
				go handleFile(event.Name)
			}

			if event.Op&fsnotify.Write == fsnotify.Write {
				go handleFile(event.Name)
			}

		case err := <-watcher.Errors:
			log.Println("Watcher Error:", err)
		}
	}
}

func handleFile(path string) {

	info, err := os.Stat(path)
	if err != nil {
		return
	}

	if info.IsDir() {
		return
	}

	ext := strings.ToLower(filepath.Ext(path))

	switch ext {
	case ".tmp", ".crdownload", ".part":
		return
	}

	if !waitUntilReady(path) {
		return
	}

	moveFile(path)
}

func waitUntilReady(path string) bool {

	var previous int64 = -1

	for i := 0; i < 20; i++ {

		info, err := os.Stat(path)

		if err != nil {
			time.Sleep(500 * time.Millisecond)
			continue
		}

		if info.Size() == previous && info.Size() > 0 {
			return true
		}

		previous = info.Size()

		time.Sleep(500 * time.Millisecond)
	}

	return false
}

func moveFile(src string) {

	ext := strings.ToLower(filepath.Ext(src))
	category := getCategory(ext)

	now := time.Now()

	destFolder := filepath.Join(
		watchFolder,
		now.Format("2006"),
		now.Format("01-January"),
		now.Format("02"),
		category,
	)

	if err := os.MkdirAll(destFolder, os.ModePerm); err != nil {
		log.Println(err)
		return
	}

	dest := filepath.Join(destFolder, filepath.Base(src))
	dest = uniqueName(dest)

	if err := os.Rename(src, dest); err != nil {
		log.Println(err)
		return
	}

	fmt.Printf("✓ %s -> %s\n",
		filepath.Base(dest),
		category,
	)
}

func getCategory(ext string) string {

	switch ext {

	case ".pdf":
		return "PDF"

	case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".svg":
		return "Images"

	case ".doc", ".docx":
		return "Word"

	case ".xls", ".xlsx", ".csv":
		return "Excel"

	case ".ppt", ".pptx":
		return "PowerPoint"

	case ".zip", ".rar", ".7z", ".tar", ".gz":
		return "Archives"

	case ".mp4", ".mkv", ".avi", ".mov", ".wmv":
		return "Videos"

	case ".mp3", ".wav", ".aac", ".flac":
		return "Audio"

	case ".exe", ".msi":
		return "Applications"

	case ".txt":
		return "Text"

	default:
		return "Others"
	}
}

func uniqueName(path string) string {

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return path
	}

	dir := filepath.Dir(path)
	ext := filepath.Ext(path)
	name := strings.TrimSuffix(filepath.Base(path), ext)

	for i := 1; ; i++ {

		newPath := filepath.Join(
			dir,
			fmt.Sprintf("%s (%d)%s", name, i, ext),
		)

		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			return newPath
		}
	}
}