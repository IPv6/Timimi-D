package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// A message as the browser sends it: 4-byte length, then JSON
func message(t *testing.T, data indata) *bytes.Buffer {
	t.Helper()
	body, _ := json.Marshal(data)
	var buf bytes.Buffer
	post(body, &buf)
	return &buf
}

func TestWikiPath(t *testing.T) {
	dir := t.TempDir()
	good := []string{filepath.Join(dir, "wiki.html"), filepath.Join(dir, "Wiki.HTM"), filepath.Join(dir, "a", "..", "w.html")}
	for _, p := range good {
		if _, err := wikiPath(p); err != nil {
			t.Errorf("%s refused: %v", p, err)
		}
	}
	bad := []string{"", "wiki.html", filepath.Join(dir, ".bashrc"), filepath.Join(dir, "notes.txt"), filepath.Join(dir, "wiki.html", "..", "x.sh")}
	for _, p := range bad {
		if _, err := wikiPath(p); err == nil {
			t.Errorf("%s allowed", p)
		}
	}
}

func TestSaveKeepsPermissionsAndLeavesNoTemp(t *testing.T) {
	dir := t.TempDir()
	wiki := filepath.Join(dir, "wiki.html")
	os.WriteFile(wiki, []byte("old"), 0600)
	r := handle(message(t, indata{Path: wiki, Content: "new"}))
	if !r.OK || r.Path != wiki {
		t.Fatalf("reply %+v", r)
	}
	if got, _ := os.ReadFile(wiki); string(got) != "new" {
		t.Errorf("content %q", got)
	}
	if info, _ := os.Stat(wiki); runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Errorf("permissions %v, want 0600", info.Mode().Perm())
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("files left in the folder: %d", len(entries))
	}
}

func TestNewFileGets0644(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no Unix permissions")
	}
	wiki := filepath.Join(t.TempDir(), "new.html")
	if r := handle(message(t, indata{Path: wiki, Content: "x"})); !r.OK {
		t.Fatalf("reply %+v", r)
	}
	if info, _ := os.Stat(wiki); info.Mode().Perm() != 0644 {
		t.Errorf("permissions %v, want 0644", info.Mode().Perm())
	}
}

func TestSymlinkStaysALink(t *testing.T) {
	dir := t.TempDir()
	target, link := filepath.Join(dir, "real.html"), filepath.Join(dir, "link.html")
	os.WriteFile(target, []byte("old"), 0644)
	if err := os.Symlink(target, link); err != nil {
		t.Skip("no symlinks here")
	}
	if r := handle(message(t, indata{Path: link, Content: "new"})); !r.OK {
		t.Fatalf("reply %+v", r)
	}
	if info, _ := os.Lstat(link); info.Mode()&os.ModeSymlink == 0 {
		t.Error("the link was replaced by a file")
	}
	if got, _ := os.ReadFile(target); string(got) != "new" {
		t.Errorf("target content %q", got)
	}
}

func TestLinkToOtherFileRefused(t *testing.T) {
	dir := t.TempDir()
	target, link := filepath.Join(dir, "profile"), filepath.Join(dir, "wiki.html")
	os.WriteFile(target, []byte("keep"), 0644)
	if err := os.Symlink(target, link); err != nil {
		t.Skip("no symlinks here")
	}
	if r := handle(message(t, indata{Path: link, Content: "PWNED"})); r.OK {
		t.Fatalf("reply %+v", r)
	}
	if got, _ := os.ReadFile(target); string(got) != "keep" {
		t.Errorf("target overwritten: %q", got)
	}
}

func TestRefusedPathWritesNothing(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, ".bashrc")
	r := handle(message(t, indata{Path: target, Content: "PWNED"}))
	if r.OK || r.Error == "" {
		t.Fatalf("reply %+v", r)
	}
	if _, err := os.Stat(target); err == nil {
		t.Error("file written")
	}
}

func TestMissingFolderIsAnError(t *testing.T) {
	r := handle(message(t, indata{Path: filepath.Join(t.TempDir(), "nope", "wiki.html"), Content: "x"}))
	if r.OK || r.Error == "" {
		t.Fatalf("reply %+v", r)
	}
}

func TestBackupWithZeroSettingsDoesNotCrash(t *testing.T) {
	dir := t.TempDir()
	wiki := filepath.Join(dir, "wiki.html")
	for _, strategy := range []string{"toh", "psave", "fifo"} {
		r := handle(message(t, indata{Path: wiki, Content: "x", Bstrategy: strategy, MessageID: 10, Tohrecent: "0", Tohlevel: "0", Psint: "0", Fint: "0", Bpath: "backups"}))
		if !r.OK || r.Warning != "" {
			t.Errorf("%s: reply %+v", strategy, r)
		}
	}
	if entries, _ := os.ReadDir(filepath.Join(dir, "backups")); len(entries) == 0 {
		t.Error("no backups written")
	}
}

func TestBackupFailureIsAWarning(t *testing.T) {
	dir := t.TempDir()
	wiki := filepath.Join(dir, "wiki.html")
	os.WriteFile(filepath.Join(dir, "blocker"), []byte("a file, not a folder"), 0644)
	r := handle(message(t, indata{Path: wiki, Content: "x", Bstrategy: "fifo", Fint: "5", MessageID: 1, Bpath: "blocker"}))
	if !r.OK || r.Warning == "" || r.Backup != "" {
		t.Fatalf("reply %+v", r)
	}
}

func TestBadMessages(t *testing.T) {
	for name, in := range map[string][]byte{
		"empty":    {},
		"too long": {0xff, 0xff, 0xff, 0xff},
		"cut off":  {10, 0, 0, 0, '{'},
		"not json": append([]byte{3, 0, 0, 0}, "abc"...),
	} {
		if r := handle(bytes.NewReader(in)); r.OK || r.Error == "" {
			t.Errorf("%s: reply %+v", name, r)
		}
	}
}
