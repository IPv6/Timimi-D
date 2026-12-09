<p align="center">
<img src="https://raw.githubusercontent.com/ibnishak/Timimi/master/resources/fish.png" width=400/>
</p>


<h2 align="center">Webextensions for Tiddlywiki</h2>
<p align="center">
<a href="https://github.com/prettier/prettier" class="rich-diff-level-one">
	<img src="https://camo.githubusercontent.com/687a8ae8d15f9409617d2cc5a30292a884f6813a/68747470733a2f2f696d672e736869656c64732e696f2f62616467652f636f64655f7374796c652d70726574746965722d6666363962342e7376673f7374796c653d666c61742d737175617265" alt="code style: prettier" data-canonical-src="https://img.shields.io/badge/code_style-prettier-ff69b4.svg?style=flat-square" style="max-width:100%;">
</a>
<a href="https://GitHub.com/ibnishak/timimi/graphs/commit-activity" class="rich-diff-level-one">
	<img src="https://camo.githubusercontent.com/0e6a3f975d68b438efec82fef1f9491600606df8/68747470733a2f2f696d672e736869656c64732e696f2f62616467652f4d61696e7461696e65642533462d7965732d677265656e2e737667" alt="Maintenance" data-canonical-src="https://img.shields.io/badge/Maintained%3F-yes-green.svg" style="max-width:100%;">
</a>
	<img src="resources/golang.svg" style="max-width:100%;">
	<img src="resources/licence.svg" style="max-width:100%;">
	<a href="https://tiddlywiki.com/" target="_blank"><img src="resources/tw.svg" style="max-width:100%;"></a>
</a>
</p>


<br/><br/><br/>



- [Updates](#updates)
- [Intro](#intro)
- [How saving works](#how-saving-works)
- [Supported browsers](#supported-browsers)
- [Supported OS](#supported-os)
- [Installation](#installation)
- [Usage](#usage)
- [Pros](#pros)
- [Cons](#cons)
- [Credits](#credits)
	- [Logo credits](#logo-credits)


### Updates

* December 2026 (3.0.0): Manifest V3 for Chrome and Firefox. Saves through TiddlyWiki's custom saver hook (`$tw.customSaver`), so TiddlyWiki 5.1.23+ and [DifflyWiki](https://github.com/IPv6/DifflyWiki) are supported; TiddlyFox-style saving stays for older TiddlyWiki 5 and TiddlyWiki Classic. The file written is taken from the page's own address, and the page is told "saved" only after the file is really written.
* April 27, 2020: Timimi now supports chrome, chromium, opera in addition to firefox
* July 20, 2019: Thanks to the efforts by [@YakovL](https://github.com/YakovL), timimi has basic support for saving Tiddlywiki Classic too!

### Intro

Timimi is a browser extension that allows user to save standalone tiddlywiki - both TW5 and TW-Classic. In addition, Timimi also provides ability to backup the tiddlywiki files to a path of user's choice.

### How saving works

1. `page-saver.js` runs in the page before its own scripts and offers `$tw.customSaver.save(text, method, callback)`. TiddlyWiki 5.1.23+ and DifflyWiki use it when present.
2. Older TiddlyWiki 5 and TiddlyWiki Classic save through the TiddlyFox message box (`#tiddlyfox-message-box`); `classic-io.js` points Classic's `mozillaSaveFile` at it. The box is only added to TiddlyWiki pages.
3. `content-script.js` passes the text to `background.js`, which works out the file from the page's `file://` address and sends it to the native host `timimi` (the Go program in `host/`), which writes it and the backups. A page can only ask for its own file, or an `.html`/`.htm` file in its own folder.

The JavaScript is the same in `addon-chrome` and `addon-firefox`; only the manifests and icons differ.

**Chrome extension ID.** `addon-chrome/manifest.json` carries a public `key`, so the unpacked extension always gets the ID `agidmgmlefjhipghjcnhajklenplpmne`, wherever its folder is. The installers allow that ID and the Chrome Web Store one (`mnggafnmmhdoplbffagjihajeeikgbcg`). The matching private key (`chrome-extension-key.pem`) is not in git. Remove `key` before uploading to the Chrome Web Store.

**Chrome profiles.** Chrome looks for the host's manifest (`timimi.json`) in `NativeMessagingHosts` inside its user data folder, so all profiles of one Chrome share it. A Chrome started with another `--user-data-dir` needs its own copy there, or one installed for all users (`/Library/Google/Chrome/NativeMessagingHosts/` on macOS, `/etc/opt/chrome/native-messaging-hosts/` on Linux). On Windows the host is registered per user in the registry, which every profile sees.

**Browser settings.** Chrome: turn on "Allow access to file URLs" for the extension. Firefox: the add-on needs access to `file:///*`; if it is not granted at install, grant it in the add-on's Permissions tab.

### Supported browsers


* Firefox 128+
* Chrome 111+
* Chromium, Edge, Opera, Brave - corresponding to Chrome 111+ (the host manifest has to be installed in each browser's own folder)



### Supported OS

* Debian based systems - Debian, Ubuntu, Elementary, Mint etc
* Arch based systems - Arch Linux, Antergos, Manjaro etc
* Mac OSX
* Windows 7 and later.

PS: All OSes are 64bit systems. If anyone needs support for 32 bit systems, you will have to compile the host in the target system, Open an issue for assistance.


### Installation

Please see: https://ibnishak.github.io/Timimi/

### Usage

Please see: https://ibnishak.github.io/Timimi/

### Pros

* Standalone Tiddlywikis can be saved anywhere in the filesystem where you have permission to save files.
* User can install and forget. No need to run a server, does not require continued user interactions
* 4 different backup strategies

### Cons

Cannot be used in android

### Credits

#### Logo credits

Icons made by [Freepik](http://www.freepik.com) from <a href="https://www.flaticon.com/" title="Flaticon">www.flaticon.com</a> is licensed by <a href="http://creativecommons.org/licenses/by/3.0/" title="Creative Commons BY 3.0" target="_blank">CC 3.0 BY</a>




