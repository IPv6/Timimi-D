// Timimi-D installer for macOS and Linux. Copies the timimi-d host program (found next to this
// installer) into the user's folder and registers it with browsers by writing their
// timimi_d.json host manifest (browsers allow no "-" in host names).
//
//	timimi-d-installer                     asks which browsers
//	timimi-d-installer chrome firefox      installs for these browsers
//	timimi-d-installer --dir <folder>      for a Chrome-type browser started with --user-data-dir=<folder>
//	timimi-d-installer --list              shows the browsers it knows
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// The host's name as browsers know it, and the extensions allowed to start it (the Chrome ID is
// pinned by the "key" in the extension's manifest)
const hostName = "timimi_d"

var chromeOrigins = []string{"chrome-extension://agidmgmlefjhipghjcnhajklenplpmne/"}
var firefoxExtensions = []string{"timimi-d@ipv6.github.io"}

type browser struct {
	id, name string
	firefox  bool
	mac      string // host manifest folder, relative to the home folder ("" = not on this system)
	linux    string
}

var browsers = []browser{
	{"chrome", "Google Chrome", false, "Library/Application Support/Google/Chrome/NativeMessagingHosts", ".config/google-chrome/NativeMessagingHosts"},
	{"chromium", "Chromium", false, "Library/Application Support/Chromium/NativeMessagingHosts", ".config/chromium/NativeMessagingHosts"},
	{"edge", "Microsoft Edge", false, "Library/Application Support/Microsoft Edge/NativeMessagingHosts", ".config/microsoft-edge/NativeMessagingHosts"},
	{"brave", "Brave", false, "Library/Application Support/BraveSoftware/Brave-Browser/NativeMessagingHosts", ".config/BraveSoftware/Brave-Browser/NativeMessagingHosts"},
	{"firefox", "Firefox", true, "Library/Application Support/Mozilla/NativeMessagingHosts", ".mozilla/native-messaging-hosts"},
	{"firefox-snap", "Firefox (snap)", true, "", "snap/firefox/common/.mozilla/native-messaging-hosts"},
}

// A place to register the host: a host manifest folder, and the kind of manifest it takes
type target struct {
	name, dir string
	firefox   bool
	snap      bool
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--list" {
		for _, b := range available(runtime.GOOS) {
			fmt.Printf("%-13s %s\n", b.id, b.name)
		}
		return
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fail("could not find your home folder: %v", err)
	}
	here, err := os.Executable()
	if err != nil {
		fail("could not find the installer's own folder: %v", err)
	}
	host := filepath.Join(filepath.Dir(here), "timimi-d")
	// The Intel build runs on Apple silicon too (through Rosetta), only slower
	if runtime.GOOS == "darwin" && runtime.GOARCH == "amd64" {
		if out, err := exec.Command("sysctl", "-n", "sysctl.proc_translated").Output(); err == nil && strings.TrimSpace(string(out)) == "1" {
			fmt.Println("Note: this Mac has Apple silicon, and this is the package for Intel Macs; the macos-silicon package suits it better.")
		}
	}
	if _, err := os.Stat(host); err != nil {
		fail("the timimi-d program should be next to the installer: %v", err)
	}

	targets, err := chooseTargets(os.Args[1:], runtime.GOOS, home, os.Stdin, os.Stdout)
	if err != nil {
		fail("%v", err)
	}
	if len(targets) == 0 {
		fmt.Println("Nothing to install.")
		return
	}
	for _, t := range targets {
		program, manifest, err := install(t, host, runtime.GOOS, home)
		if err != nil {
			fail("%s: %v", t.name, err)
		}
		fmt.Printf("%s: %s\n  host program %s\n", t.name, manifest, program)
	}
	fmt.Println("Done. In Chrome-type browsers, turn on \"Allow access to file URLs\" for the extension.")
}

func fail(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "Timimi-D installer: "+format+"\n", args...)
	os.Exit(1)
}

func available(goos string) []browser {
	var list []browser
	for _, b := range browsers {
		if b.folder(goos) != "" {
			list = append(list, b)
		}
	}
	return list
}

func (b browser) folder(goos string) string {
	switch goos {
	case "darwin":
		return b.mac
	case "linux":
		return b.linux
	}
	return ""
}

func (b browser) target(goos, home string) target {
	return target{b.name, filepath.Join(home, b.folder(goos)), b.firefox, b.id == "firefox-snap"}
}

// Whether the browser seems to be used: the folder with its own data exists. For Chrome-type
// browsers that holds the host manifest folder; Firefox keeps its data apart from it.
func (b browser) found(goos, home string) bool {
	_, err := os.Stat(filepath.Join(home, b.dataFolder(goos)))
	return err == nil
}

func (b browser) dataFolder(goos string) string {
	switch b.id + "/" + goos {
	case "firefox/darwin":
		return "Library/Application Support/Firefox"
	case "firefox/linux":
		return ".mozilla/firefox"
	case "firefox-snap/linux":
		return "snap/firefox"
	}
	return filepath.Dir(b.folder(goos))
}

// The browsers to install for, from the command line or, without arguments, by asking
func chooseTargets(args []string, goos, home string, in io.Reader, out io.Writer) ([]target, error) {
	list := available(goos)
	if len(list) == 0 {
		return nil, fmt.Errorf("this installer is for macOS and Linux; on Windows use the setup program")
	}
	var targets []target
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--dir" || strings.HasPrefix(arg, "--dir="):
			dir := strings.TrimPrefix(arg, "--dir=")
			if arg == "--dir" {
				if i++; i == len(args) {
					return nil, fmt.Errorf("--dir needs a folder")
				}
				dir = args[i]
			}
			abs, err := filepath.Abs(dir)
			if err != nil {
				return nil, err
			}
			targets = append(targets, target{"Chrome data folder " + abs, filepath.Join(abs, "NativeMessagingHosts"), false, false})
		default:
			b, ok := byID(list, arg)
			if !ok {
				return nil, fmt.Errorf("unknown browser %q (see --list)", arg)
			}
			targets = append(targets, b.target(goos, home))
		}
	}
	if len(args) > 0 {
		return targets, nil
	}
	return ask(list, goos, home, in, out)
}

func byID(list []browser, id string) (browser, bool) {
	for _, b := range list {
		if b.id == id {
			return b, true
		}
	}
	return browser{}, false
}

func ask(list []browser, goos, home string, in io.Reader, out io.Writer) ([]target, error) {
	var found []target
	fmt.Fprintln(out, "Install Timimi-D for which browsers?")
	for i, b := range list {
		mark := ""
		if b.found(goos, home) {
			mark = "  (found)"
			found = append(found, b.target(goos, home))
		}
		fmt.Fprintf(out, "  %d. %s%s\n", i+1, b.name, mark)
	}
	fmt.Fprint(out, "Numbers separated by spaces, or Enter for all found: ")
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && err != io.EOF {
		return nil, err
	}
	if strings.TrimSpace(line) == "" {
		return found, nil
	}
	var targets []target
	for _, word := range strings.FieldsFunc(line, func(r rune) bool { return r == ' ' || r == ',' || r == '\n' || r == '\r' }) {
		n, err := strconv.Atoi(word)
		if err != nil || n < 1 || n > len(list) {
			return nil, fmt.Errorf("not one of the numbers: %q", word)
		}
		targets = append(targets, list[n-1].target(goos, home))
	}
	return targets, nil
}

// Where the host program goes. Snap Firefox can only start programs inside its own folder.
func execPath(t target, goos, home string) string {
	if t.snap {
		return filepath.Join(home, "snap/firefox/common/.mozilla/timimi-d/timimi-d")
	}
	if goos == "darwin" {
		return filepath.Join(home, "Library/Application Support/timimi-d/timimi-d")
	}
	return filepath.Join(home, ".local/share/timimi-d/timimi-d")
}

func manifestJSON(t target, exec string) []byte {
	m := map[string]interface{}{
		"name":        hostName,
		"description": "Timimi-D: saves TiddlyWiki and DifflyWiki files",
		"path":        exec,
		"type":        "stdio",
	}
	if t.firefox {
		m["allowed_extensions"] = firefoxExtensions
	} else {
		m["allowed_origins"] = chromeOrigins
	}
	out, _ := json.MarshalIndent(m, "", "  ")
	return append(out, '\n')
}

func install(t target, host, goos, home string) (exec, manifest string, err error) {
	exec = execPath(t, goos, home)
	if err = copyFile(host, exec, 0755); err != nil {
		return
	}
	manifest = filepath.Join(t.dir, hostName+".json")
	err = writeFile(manifest, manifestJSON(t, exec), 0644)
	return
}

func copyFile(src, dst string, mode os.FileMode) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return writeFile(dst, data, mode)
}

// Writes a new file next to the old one and renames it over: a running host keeps its own copy,
// and macOS never sees a signed program changed in place (which it would refuse to start)
func writeFile(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".new-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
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
