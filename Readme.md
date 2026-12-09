<p align="center">
<img src="https://raw.githubusercontent.com/ibnishak/Timimi/master/resources/fish.png" width=400/>
</p>
<h2 align="center">Webextensions for Tiddlywiki and DifflyWiki</h2>

### Updates

* December 2026 (3.0.0): Manifest V3 for Chrome and Firefox. Saves through TiddlyWiki's custom saver hook (`$tw.customSaver`), so TiddlyWiki 5.1.23+ and [DifflyWiki](https://github.com/IPv6/DifflyWiki) are supported; TiddlyFox-style saving stays for older TiddlyWiki 5 and TiddlyWiki Classic. The file written is taken from the page's own address, and the page is told "saved" only after the file is really written. Renamed to Timimi-D, so it installs next to the original Timimi without clashing: the host program is `timimi-d`, registered with browsers as `timimi_d` (browsers allow no `-` in host names), and the Firefox add-on ID is `timimi-d@ipv6.github.io`.
* April 27, 2020: Timimi now supports chrome, chromium, opera in addition to firefox
* July 20, 2019: Thanks to the efforts by [@YakovL](https://github.com/YakovL), timimi has basic support for saving Tiddlywiki Classic too!

### Intro

Timimi-D is a browser extension that allows user to save standalone Tiddlywiki (both TW5 and TW-Classic) and [DifflyWiki](https://github.com/IPv6/DifflyWiki). In addition, Timimi-D also provides ability to backup the Tiddlywiki/DifflyWiki files to a path of user's choice. It is a fork of [Timimi](https://github.com/ibnishak/Timimi) by Rizwan Ishak.

### Supported browsers

* Firefox 128+
* Chrome 111+
* Chromium, Edge, Opera, Brave - corresponding to Chrome 111+ (the host manifest has to be installed in each browser's own folder)

### Supported OS

* macOS (Apple silicon and Intel)
* Windows 10 and later, 64-bit
* Linux, 64-bit x86 and ARM

For other systems, build the host with `go build` in `host/`.

### 2026: Installation

Everything below comes with each [GitHub release](https://github.com/IPv6/Timimi-D/releases), or from `installer/build.sh` (needs Go 1.21+; output in `dist/`).

1. Install the extension:
   * In Chrome-type browsers unzip `timimi-d-<version>-chrome-extension.zip`, load the folder as an unpacked extension and turn on "Allow access to file URLs" in its details.
   * In Firefox, drag `timimi-d-<version>-firefox-extension.xpi` into Firefox, or install via about:addons > gear > Install Add-on From File. Turn on "Allow access to file URLs" in its details.
2. Install the host program:
   * **macOS / Linux:** unpack `timimi-d-<version>-macos-silicon.tar.gz` (Apple silicon), `timimi-d-<version>-macos-intel.tar.gz` (Intel Mac) or `timimi-d-<version>-linux-<arch>.tar.gz` and run `./timimi-d-installer`. It offers Chrome, Chromium, Edge, Brave and Firefox (Enter installs for all browsers it finds), or takes them as arguments (`./timimi-d-installer chrome firefox`). For a browser started with its own `--user-data-dir`, run `./timimi-d-installer --dir <that folder>`.
   * **Windows:** run `Timimi-D-Setup-<version>.exe`. It installs for your account only (no admin rights) and registers the host with Chrome, Chromium, Edge, Brave and Firefox. Building it needs NSIS (`makensis`); without it, `dist/windows/` holds everything to run `makensis -DVERSION=<version> timimi-d.nsi` later.

* The original project's site: https://ibnishak.github.io/Timimi/
* General usage (backups, etc) is same as with Timimi: https://ibnishak.github.io/Timimi/

* Pros: User can install and forget. No need to run a server, does not require continued user interactions
* Pros: Standalone DifflyWikis/Tiddlywikis can be saved anywhere in the filesystem where you have permission to save files.
* Pros: 4 different backup strategies
* Cons: Cannot be used in Android (use [Tiddloid](https://github.com/donmor/Tiddloid) instead)

### 2026: How saving works

1. `page-saver.js` runs in the page before its own scripts and offers `$tw.customSaver.save(text, method, callback)`. TiddlyWiki 5.1.23+ and [DifflyWiki](https://github.com/IPv6/DifflyWiki) use it when present.
2. Older TiddlyWiki 5 and TiddlyWiki Classic save through the TiddlyFox message box (`#tiddlyfox-message-box`); `classic-io.js` points Classic's `mozillaSaveFile` at it. The box is only added to TiddlyWiki pages.
3. `content-script.js` passes the text to `background.js`, which works out the file from the page's `file://` address and sends it to the native host `timimi_d` (the Go program `timimi-d`, in `host/`), which writes it and the backups. A page can only ask for its own file, or an `.html`/`.htm` file in its own folder.

The JavaScript is the same in `addon-chrome` and `addon-firefox`; only the manifests and icons differ.

**The host program** (`host/`, plain Go with no dependencies) is started by the browser for each save and answers once, with `{"ok":true,"path":…,"backup":…}` or `{"ok":false,"error":…}`. It:

* writes only absolute paths to `.html`/`.htm` files, and refuses a link that points to any other kind of file;
* writes into a temporary file next to the wiki and then renames it over the wiki, so a failed save never leaves a half-written wiki; the file keeps its permissions (a new one gets `0644`), and a symbolic link stays a link (this needs write access to the wiki's folder, not just to the file);
* reports a failed backup as a warning (the wiki itself was saved), shown by the extension as a notification;
* logs errors to `timimi-d.log` in the user's cache folder (`~/Library/Caches/timimi-d` on macOS, `~/.cache/timimi-d` on Linux, `%LocalAppData%\timimi-d` on Windows).

Build it with `go build` in `host/`; `go test` runs its tests.

**Chrome extension ID.** `addon-chrome/manifest.json` carries a public `key`, so the unpacked extension always gets the ID `agidmgmlefjhipghjcnhajklenplpmne`, wherever its folder is. The installers allow only that ID. The matching private key (`chrome-extension-key.pem`) is not in git. To publish in the Chrome Web Store, remove `key` before uploading and add the store's ID to the installers' allowed list.

**Chrome profiles.** Chrome looks for the host's manifest (`timimi_d.json`) in `NativeMessagingHosts` inside its user data folder, so all profiles of one Chrome share it. A Chrome started with another `--user-data-dir` needs its own copy there, or one installed for all users (`/Library/Google/Chrome/NativeMessagingHosts/` on macOS, `/etc/opt/chrome/native-messaging-hosts/` on Linux). On Windows the host is registered per user in the registry, which every profile sees.

**Browser settings.** Chrome: turn on "Allow access to file URLs" for the extension. Firefox: the add-on needs access to `file:///*`; if it is not granted at install, grant it in the add-on's Permissions tab.

### Credits

Icons made by [Freepik](http://www.freepik.com) from <a href="https://www.flaticon.com/" title="Flaticon">www.flaticon.com</a> is licensed by <a href="http://creativecommons.org/licenses/by/3.0/" title="Creative Commons BY 3.0" target="_blank">CC 3.0 BY</a>




