Timimi-D saves TiddlyWiki and DifflyWiki files opened from disk (file://) straight back into the
same file. This package holds its helper program (timimi-d) and an installer that registers it
with your browsers. You also need the Timimi-D browser extension.

Install: open a terminal in this folder and run

  ./timimi-d-installer                    asks which browsers (Enter = all found)
  ./timimi-d-installer chrome firefox     these browsers (--list shows them all)
  ./timimi-d-installer --dir <folder>     a Chrome-type browser started with --user-data-dir=<folder>

The helper goes to ~/Library/Application Support/timimi-d (macOS) or ~/.local/share/timimi-d (Linux).
Profiles inside one browser share the registration; a browser started with its own
--user-data-dir needs the --dir form. In Chrome-type browsers, turn on "Allow access to file
URLs" in the extension's details.

macOS: if the installer is blocked as downloaded from the internet, run
  xattr -d com.apple.quarantine timimi-d-installer timimi-d
Errors are logged to ~/Library/Caches/timimi-d/timimi-d.log (macOS) or ~/.cache/timimi-d/timimi-d.log.
