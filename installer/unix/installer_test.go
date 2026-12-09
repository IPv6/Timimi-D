package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlaces(t *testing.T) {
	home := "/home/richie"
	tables := []struct {
		goos, id, exec, dir string
	}{
		{"darwin", "chrome", "/home/richie/Library/Application Support/timimi-d/timimi-d", "/home/richie/Library/Application Support/Google/Chrome/NativeMessagingHosts"},
		{"darwin", "chromium", "/home/richie/Library/Application Support/timimi-d/timimi-d", "/home/richie/Library/Application Support/Chromium/NativeMessagingHosts"},
		{"darwin", "firefox", "/home/richie/Library/Application Support/timimi-d/timimi-d", "/home/richie/Library/Application Support/Mozilla/NativeMessagingHosts"},
		{"linux", "chrome", "/home/richie/.local/share/timimi-d/timimi-d", "/home/richie/.config/google-chrome/NativeMessagingHosts"},
		{"linux", "chromium", "/home/richie/.local/share/timimi-d/timimi-d", "/home/richie/.config/chromium/NativeMessagingHosts"},
		{"linux", "firefox", "/home/richie/.local/share/timimi-d/timimi-d", "/home/richie/.mozilla/native-messaging-hosts"},
		{"linux", "firefox-snap", "/home/richie/snap/firefox/common/.mozilla/timimi-d/timimi-d", "/home/richie/snap/firefox/common/.mozilla/native-messaging-hosts"},
	}
	for _, table := range tables {
		b, ok := byID(available(table.goos), table.id)
		if !ok {
			t.Fatalf("%s not available on %s", table.id, table.goos)
		}
		tg := b.target(table.goos, home)
		if e := execPath(tg, table.goos, home); e != table.exec || tg.dir != table.dir {
			t.Errorf("%s on %s: got %s and %s", table.id, table.goos, e, tg.dir)
		}
	}
	if _, ok := byID(available("darwin"), "firefox-snap"); ok {
		t.Error("snap offered on macOS")
	}
}

func TestArguments(t *testing.T) {
	got, err := chooseTargets([]string{"firefox", "--dir", "/data/work-chrome", "--dir=/data/other"}, "linux", "/h", nil, nil)
	if err != nil || len(got) != 3 {
		t.Fatalf("got %v, %v", got, err)
	}
	if got[1].dir != "/data/work-chrome/NativeMessagingHosts" || got[1].firefox || got[2].dir != "/data/other/NativeMessagingHosts" {
		t.Errorf("--dir targets %+v %+v", got[1], got[2])
	}
	if _, err := chooseTargets([]string{"netscape"}, "linux", "/h", nil, nil); err == nil {
		t.Error("unknown browser accepted")
	}
	if _, err := chooseTargets([]string{"--dir"}, "linux", "/h", nil, nil); err == nil {
		t.Error("--dir without a folder accepted")
	}
	if _, err := chooseTargets(nil, "windows", "/h", nil, nil); err == nil {
		t.Error("windows accepted")
	}
}

func TestAskDefaultsToFoundBrowsers(t *testing.T) {
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, ".mozilla", "firefox"), 0755)
	var out strings.Builder
	got, err := chooseTargets(nil, "linux", home, strings.NewReader("\n"), &out)
	if err != nil || len(got) != 1 || !got[0].firefox {
		t.Fatalf("got %v, %v", got, err)
	}
	if !strings.Contains(out.String(), "Firefox  (found)") {
		t.Errorf("menu:\n%s", out.String())
	}
	got, err = chooseTargets(nil, "linux", home, strings.NewReader("1 3\n"), &out)
	if err != nil || len(got) != 2 || got[1].name != "Microsoft Edge" {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := chooseTargets(nil, "linux", home, strings.NewReader("9\n"), &out); err == nil {
		t.Error("wrong number accepted")
	}
}

func TestInstall(t *testing.T) {
	home, src := t.TempDir(), filepath.Join(t.TempDir(), "timimi-d")
	os.WriteFile(src, []byte("program"), 0644)
	for _, id := range []string{"chrome", "firefox"} {
		b, _ := byID(available("linux"), id)
		exec, manifest, err := install(b.target("linux", home), src, "linux", home)
		if err != nil {
			t.Fatal(err)
		}
		if info, err := os.Stat(exec); err != nil || info.Mode().Perm() != 0755 {
			t.Errorf("host program %v %v", info, err)
		}
		var m map[string]interface{}
		data, _ := os.ReadFile(manifest)
		if err := json.Unmarshal(data, &m); err != nil || m["path"] != exec || m["name"] != "timimi_d" || filepath.Base(manifest) != "timimi_d.json" {
			t.Errorf("%s manifest %s: %v", id, data, err)
		}
		if _, ok := m["allowed_extensions"]; ok != (id == "firefox") {
			t.Errorf("%s manifest has the wrong kind of allowed list: %s", id, data)
		}
	}
}

func TestManifestKeepsOddPathsIntact(t *testing.T) {
	var m map[string]interface{}
	json.Unmarshal(manifestJSON(target{}, "/home/o'neil & co/timimi"), &m)
	if m["path"] != "/home/o'neil & co/timimi" {
		t.Errorf("path %v", m["path"])
	}
}

func TestFirefoxFoundByItsDataFolder(t *testing.T) {
	home := t.TempDir()
	firefox, _ := byID(available("darwin"), "firefox")
	if firefox.found("darwin", home) {
		t.Fatal("found without its data")
	}
	// Firefox on macOS keeps its data in "Firefox", and its host manifests in "Mozilla"
	os.MkdirAll(filepath.Join(home, "Library/Application Support/Firefox"), 0755)
	if !firefox.found("darwin", home) {
		t.Error("not found on macOS")
	}
	chrome, _ := byID(available("darwin"), "chrome")
	os.MkdirAll(filepath.Join(home, "Library/Application Support/Google/Chrome"), 0755)
	if !chrome.found("darwin", home) {
		t.Error("Chrome not found")
	}
}
