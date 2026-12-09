package main

import (
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func filenameWithoutExtension(fn string) string {
	return strings.TrimSuffix(fn, filepath.Ext(fn))
}

// The backup folder: next to the wiki, a folder relative to the wiki's, or an absolute one
func setbackuppath(bpath, path string) string {
	if bpath == "" {
		return filepath.Dir(path)
	} else if filepath.IsAbs(bpath) {
		return bpath
	} else {
		return filepath.Join(filepath.Dir(path), bpath)
	}
}

// A number from the settings, or def when it is missing, not a number or below min
func atoiAtLeast(s string, min, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n < min {
		return def
	}
	return n
}

// Errors go to timimi-d.log in the user's cache folder (~/Library/Caches/timimi-d on macOS,
// ~/.cache/timimi-d on Linux, %LocalAppData%\timimi-d on Windows)
func logerr(message string) {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "timimi-d")
	if os.MkdirAll(dir, 0755) != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(dir, "timimi-d.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	log.New(f, "Timimi-D ", log.LstdFlags).Println(message)
}
