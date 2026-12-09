Timimi saves TiddlyWiki and DifflyWiki files opened from disk (file://) straight back into the
same file. This package holds its helper program (timimi) and an installer that registers it
with your browsers. You also need the Timimi browser extension.

Install: open a terminal in this folder and run

  ./timimi-installer                    asks which browsers (Enter = all found)
  ./timimi-installer chrome firefox     these browsers (--list shows them all)
  ./timimi-installer --dir <folder>     a Chrome-type browser started with --user-data-dir=<folder>

The helper goes to ~/Library/Application Support/timimi (macOS) or ~/.local/share/timimi (Linux).
Profiles inside one browser share the registration; a browser started with its own
--user-data-dir needs the --dir form. In Chrome-type browsers, turn on "Allow access to file
URLs" in the extension's details.

macOS: if the installer is blocked as downloaded from the internet, run
  xattr -d com.apple.quarantine timimi-installer timimi
Errors are logged to ~/Library/Caches/timimi/timimi.log (macOS) or ~/.cache/timimi/timimi.log.
