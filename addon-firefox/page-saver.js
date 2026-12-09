// Timimi-D, in the page itself (content script in the "MAIN" world, at document_start).
// Offers TiddlyWiki's "custom saver" hook, $tw.customSaver.save(text, method, callback), the way
// TiddlyStow does. TiddlyWiki 5.1.23 and later pick it up when they start, and so does DifflyWiki.
// It only passes the text on: content-script.js (the extension's own world) takes it from here.
(() => {
  if (location.protocol !== 'file:' || window.$tw?.customSaver) return;
  const waiting = new Map();
  let nextId = 1;
  window.addEventListener('message', event => {
    const answer = event.data;
    if (event.source !== window || answer?.timimi !== 'saved' || !waiting.has(answer.id)) return;
    waiting.get(answer.id)(answer.error || null);
    waiting.delete(answer.id);
  });
  // TiddlyWiki 5 starts from an existing $tw, so this one is extended, not replaced
  window.$tw = window.$tw || {};
  window.$tw.customSaver = {
    save(text, method, callback) {
      const id = nextId++;
      waiting.set(id, callback);
      window.postMessage({ timimi: 'save', id, text }, '*');
      return true;
    },
  };
})();
