<p align="center">
<img src="https://raw.githubusercontent.com/ibnishak/Timimi/master/resources/fish.png" width=400/>
</p>
<h2 align="center">Webextensions for Tiddlywiki and DifflyWiki</h2>
<br/><br/><br/>

### Updates

* December 2026 (3.0.0): Manifest V3 for Chrome and Firefox. Saves through TiddlyWiki's custom saver hook (`$tw.customSaver`), so TiddlyWiki 5.1.23+ and [DifflyWiki](https://github.com/IPv6/DifflyWiki) are supported; TiddlyFox-style saving stays for older TiddlyWiki 5 and TiddlyWiki Classic. The file written is taken from the page's own address, and the page is told "saved" only after the file is really written.
* April 27, 2020: Timimi now supports chrome, chromium, opera in addition to firefox
* July 20, 2019: Thanks to the efforts by [@YakovL](https://github.com/YakovL), timimi has basic support for saving Tiddlywiki Classic too!

### Intro

Timimi is a browser extension that allows user to save standalone tiddlywiki - both TW5 and TW-Classic. In addition, Timimi also provides ability to backup the tiddlywiki files to a path of user's choice.

### Supported browsers

* Firefox 128+
* Chrome 111+
* Chromium, Edge, Opera, Brave - corresponding to Chrome 111+ (the host manifest has to be installed in each browser's own folder)

### Supported OS

* macOS (Apple silicon and Intel)
* Windows 10 and later, 64-bit
* Linux, 64-bit x86 and ARM

For other systems, build the host with `go build` in `host/`.

### Installation

1. Install the extension: in Chrome-type browsers load `addon-chrome` as an unpacked extension and turn on "Allow access to file URLs" in its details; in Firefox load `addon-firefox`.
2. Install the host program from a package built by `installer/build.sh` (needs Go 1.21+; output in `dist/`):
   * **macOS / Linux:** unpack `timimi-macos.tar.gz` or `timimi-linux-<arch>.tar.gz` and run `./timimi-installer`. It offers Chrome, Chromium, Edge, Brave and Firefox (Enter installs for all browsers it finds), or takes them as arguments (`./timimi-installer chrome firefox`). For a browser started with its own `--user-data-dir`, run `./timimi-installer --dir <that folder>`.
   * **Windows:** run `Timimi-Setup-<version>.exe`. It installs for your account only (no admin rights) and registers the host with Chrome, Chromium, Edge, Brave and Firefox. Building it needs NSIS (`makensis`); without it, `dist/windows/` holds everything to run `makensis -DVERSION=<version> timimi.nsi` later.

The original project's site: https://ibnishak.github.io/Timimi/

### Usage

Please see: https://ibnishak.github.io/Timimi/

### Pros

* Standalone Tiddlywikis can be saved anywhere in the filesystem where you have permission to save files.
* User can install and forget. No need to run a server, does not require continued user interactions
* 4 different backup strategies

### Cons

Cannot be used in android

### 2026: How saving works

1. `page-saver.js` runs in the page before its own scripts and offers `$tw.customSaver.save(text, method, callback)`. TiddlyWiki 5.1.23+ and DifflyWiki use it when present.
2. Older TiddlyWiki 5 and TiddlyWiki Classic save through the TiddlyFox message box (`#tiddlyfox-message-box`); `classic-io.js` points Classic's `mozillaSaveFile` at it. The box is only added to TiddlyWiki pages.
3. `content-script.js` passes the text to `background.js`, which works out the file from the page's `file://` address and sends it to the native host `timimi` (the Go program in `host/`), which writes it and the backups. A page can only ask for its own file, or an `.html`/`.htm` file in its own folder.

The JavaScript is the same in `addon-chrome` and `addon-firefox`; only the manifests and icons differ.

**The host program** (`host/`, plain Go with no dependencies) is started by the browser for each save and answers once, with `{"ok":true,"path":…,"backup":…}` or `{"ok":false,"error":…}`. It:

* writes only absolute paths to `.html`/`.htm` files, and refuses a link that points to any other kind of file;
* writes into a temporary file next to the wiki and then renames it over the wiki, so a failed save never leaves a half-written wiki; the file keeps its permissions (a new one gets `0644`), and a symbolic link stays a link (this needs write access to the wiki's folder, not just to the file);
* reports a failed backup as a warning (the wiki itself was saved), shown by the extension as a notification;
* logs errors to `timimi.log` in the user's cache folder (`~/Library/Caches/timimi` on macOS, `~/.cache/timimi` on Linux, `%LocalAppData%\timimi` on Windows).

Build it with `go build` in `host/`; `go test` runs its tests. The extension also understands the older host, which answers with a sentence.

**Chrome extension ID.** `addon-chrome/manifest.json` carries a public `key`, so the unpacked extension always gets the ID `agidmgmlefjhipghjcnhajklenplpmne`, wherever its folder is. The installers allow that ID and the Chrome Web Store one (`mnggafnmmhdoplbffagjihajeeikgbcg`). The matching private key (`chrome-extension-key.pem`) is not in git. Remove `key` before uploading to the Chrome Web Store.

**Chrome profiles.** Chrome looks for the host's manifest (`timimi.json`) in `NativeMessagingHosts` inside its user data folder, so all profiles of one Chrome share it. A Chrome started with another `--user-data-dir` needs its own copy there, or one installed for all users (`/Library/Google/Chrome/NativeMessagingHosts/` on macOS, `/etc/opt/chrome/native-messaging-hosts/` on Linux). On Windows the host is registered per user in the registry, which every profile sees.

**Browser settings.** Chrome: turn on "Allow access to file URLs" for the extension. Firefox: the add-on needs access to `file:///*`; if it is not granted at install, grant it in the add-on's Permissions tab.

### Credits

Icons made by [Freepik](http://www.freepik.com) from <a href="https://www.flaticon.com/" title="Flaticon">www.flaticon.com</a> is licensed by <a href="http://creativecommons.org/licenses/by/3.0/" title="Creative Commons BY 3.0" target="_blank">CC 3.0 BY</a>




