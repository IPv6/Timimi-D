// Timimi-D host: the browser starts it for every save (native messaging). It reads one message
// (a 4-byte length, then JSON) on stdin, writes the wiki and maybe a backup of it, and answers
// with exactly one message: {"ok":true,"path":...,"backup":...} or {"ok":false,"error":...}.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type indata struct {
	Content   string `json:"content"`
	Path      string `json:"path"`
	Bpath     string `json:"bpath"`
	Bstrategy string `json:"bstrategy"`
	MessageID int    `json:"messageId"`
	Tohrecent string `json:"tohrecent"`
	Tohlevel  string `json:"tohlevel"`
	Psint     string `json:"psint"`
	Fint      string `json:"fint"`
	TBackup   string `json:"tbackup"`
}

type reply struct {
	OK      bool   `json:"ok"`
	Path    string `json:"path,omitempty"`
	Backup  string `json:"backup,omitempty"`
	Warning string `json:"warning,omitempty"`
	Error   string `json:"error,omitempty"`
}

func main() {
	r := handle(os.Stdin)
	if r.Error != "" {
		logerr(r.Error)
	}
	if r.Warning != "" {
		logerr(r.Warning)
	}
	out, _ := json.Marshal(r)
	post(out, os.Stdout)
}

func fail(format string, args ...interface{}) reply {
	return reply{Error: fmt.Sprintf(format, args...)}
}

func handle(in io.Reader) reply {
	msg, err := receive(in)
	if err != nil {
		return fail("could not read the message from the browser: %v", err)
	}
	var data indata
	if err := json.Unmarshal(msg, &data); err != nil {
		return fail("could not read the message from the browser: %v", err)
	}
	path, err := wikiPath(data.Path)
	if err != nil {
		return fail("%v", err)
	}
	content := []byte(data.Content)
	if err := writeAtomic(path, content); err != nil {
		return fail("could not write %s: %v", path, err)
	}

	r := reply{OK: true, Path: path}
	if name, ok := backupName(data, path); ok {
		dir := setbackuppath(data.Bpath, path)
		backup := filepath.Join(dir, name)
		err := os.MkdirAll(dir, 0755)
		if err == nil {
			err = writeAtomic(backup, content)
		}
		if err != nil {
			r.Warning = fmt.Sprintf("the wiki was saved, but not its backup %s: %v", backup, err)
		} else {
			r.Backup = backup
		}
	}
	return r
}

// Only absolute paths to .html or .htm files are written, so the host can't be used to
// overwrite other files (shell profiles, configs, programs).
func wikiPath(p string) (string, error) {
	if p == "" || !filepath.IsAbs(p) {
		return "", fmt.Errorf("not an absolute path: %q", p)
	}
	p = filepath.Clean(p)
	if !isHTML(p) {
		return "", fmt.Errorf("only .html and .htm files are written, not %s", p)
	}
	return p, nil
}

func isHTML(p string) bool {
	ext := strings.ToLower(filepath.Ext(p))
	return ext == ".html" || ext == ".htm"
}

// Writes into a temporary file next to the target, then renames it over the target, so the old
// file stays whole if anything fails on the way. Keeps the file's permissions (0644 for a new
// one), and writes through a symbolic link to its target, so the link stays a link.
func writeAtomic(path string, data []byte) error {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		if !isHTML(real) {
			return fmt.Errorf("it links to %s, which is not an .html or .htm file", real)
		}
		path = real
	}
	mode := os.FileMode(0644)
	if info, err := os.Stat(path); err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("not a regular file")
		}
		mode = info.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".timimi-d-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // nothing left to remove once renamed
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
