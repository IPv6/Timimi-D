// Timimi-D, between the page and the extension (content script in the extension's own world).
// Takes saves from the page and passes them to background.js; the page itself never gets
// extension APIs. Which file is written is decided in background.js from the page's own address.
const api = globalThis.browser ?? globalThis.chrome;
const send = (text, path) => Promise.resolve(api.runtime.sendMessage({ type: 'timimi-save', text, path }))
  .then(answer => answer || { ok: false, error: 'no answer from the extension' }, error => ({ ok: false, error: error.message }));

// $tw.customSaver (page-saver.js): asked with window.postMessage, answered the same way
window.addEventListener('message', event => {
  const ask = event.data;
  if (event.source !== window || ask?.timimi !== 'save' || typeof ask.text !== 'string') return;
  send(ask.text).then(answer => window.postMessage({ timimi: 'saved', id: ask.id, error: answer.ok ? null : answer.error }, '*'));
});

// TiddlyFox protocol, for TiddlyWiki 5 before 5.1.23 and for TiddlyWiki Classic: the page puts the
// text into an element in #tiddlyfox-message-box and fires "tiddlyfox-save-file" on it. Only on
// TiddlyWiki pages, so other pages (such as DifflyWiki) never get an extra element in their DOM.
function isTiddlyWiki() {
  const version = document.getElementById('versionArea');
  return !!(document.querySelector('meta[name="application-name"][content="TiddlyWiki"]')
    || (document.getElementById('storeArea') && version && /TiddlyWiki/.test(version.textContent)));
}

function watchMessageBox() {
  if (!isTiddlyWiki()) return;
  let box = document.getElementById('tiddlyfox-message-box');
  if (!box) {
    box = document.createElement('div');
    box.id = 'tiddlyfox-message-box';
    box.style.display = 'none';
    document.body.appendChild(box);
  }
  box.addEventListener('tiddlyfox-save-file', event => {
    const message = event.target;
    send(message.getAttribute('data-tiddlyfox-content') || '', message.getAttribute('data-tiddlyfox-path')).then(answer => {
      message.remove();
      // The protocol has no way to report an error back, so it is shown here
      if (!answer.ok) return alert('Timimi-D could not save the wiki:\n' + answer.error);
      message.dispatchEvent(new Event('tiddlyfox-have-saved-file', { bubbles: true }));
    });
  });
}

if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', watchMessageBox);
else watchMessageBox();
