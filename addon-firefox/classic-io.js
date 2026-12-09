// Timimi-D, in the page itself (content script in the "MAIN" world, at document_idle), for
// TiddlyWiki Classic only. Classic saves through mozillaSaveFile(); this version sends the text
// through the TiddlyFox message box (see content-script.js). It runs after the page's own scripts,
// because Classic defines its own mozillaSaveFile that has to be replaced.
(() => {
  const version = document.getElementById('versionArea');
  if (location.protocol !== 'file:' || !document.getElementById('storeArea') || !version || !/TiddlyWiki/.test(version.textContent)) return;

  window.mozillaLoadFile = function (path) {
    try {
      const request = new XMLHttpRequest();
      request.open('GET', 'file:///' + encodeURIComponent(path), false);
      request.send(null);
      return request.responseText;
    } catch (e) {
      return false;
    }
  };

  window.mozillaSaveFile = function (path, content) {
    const box = document.getElementById('tiddlyfox-message-box');
    if (!box) return false;
    const message = document.createElement('div');
    message.setAttribute('data-tiddlyfox-path', path);
    message.setAttribute('data-tiddlyfox-content', content);
    box.appendChild(message);
    message.dispatchEvent(new Event('tiddlyfox-save-file', { bubbles: true }));
    return true;
  };

  // The I/O events Classic's saver understands
  window.eventBasedIO = {
    save: { name: 'tiddlyfox-save-file' },
    saved: { name: 'tiddlyfox-have-saved-file' },
  };
})();
