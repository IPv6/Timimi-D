// Timimi background: receives saves from wiki pages (content-script.js) and hands them to the
// native "timimi" host program, which writes the file and its backups on disk.
// The file to write comes from the address of the page that asked, never from the page's text.
const api = globalThis.browser ?? globalThis.chrome;

const DEFAULTS = { bpath: '', bstrategy: 'none', tohrecent: '5', tohlevel: '8', psint: '10', tint: '4', fint: '5' };

// The page's own file from its address: file:///Users/me/wiki.html -> /Users/me/wiki.html,
// file:///C:/notes/wiki.html -> C:\notes\wiki.html, file://server/share/wiki.html -> \\server\share\wiki.html
function filePathOf(url) {
  const u = new URL(url);
  if (u.protocol !== 'file:') return null;
  const path = decodeURIComponent(u.pathname);
  if (u.host) return '\\\\' + u.host + path.replace(/\//g, '\\');
  if (/^\/[A-Za-z]:\//.test(path)) return path.slice(1).replace(/\//g, '\\');
  return path;
}

// "a/b/../c" -> "a/c", with "/" as separator; case-insensitive on Windows
function normalized(path) {
  const parts = [];
  for (const part of path.replace(/\\/g, '/').split('/')) {
    if (part === '..') { if (parts.length > 1) parts.pop(); }
    else if (part !== '.' && !(part === '' && parts.length)) parts.push(part);
  }
  const result = parts.join('/');
  return /^[A-Za-z]:|^\/\/|^\\\\/.test(path) ? result.toLowerCase() : result;
}

// TiddlyWiki Classic and older TiddlyWiki 5 name the file to write (the wiki itself, or a backup
// next to it). Allowed: the page's own file, or an .html/.htm file inside the page's own folder.
// So a page opened from disk can't make the extension write anywhere else.
function allowedTarget(own, wanted) {
  if (!wanted || normalized(wanted) === normalized(own)) return own;
  const folder = normalized(own).replace(/\/[^/]*$/, '/');
  return /\.html?$/i.test(wanted) && normalized(wanted).startsWith(folder) ? wanted : null;
}

async function save(text, pageUrl, wanted) {
  const own = pageUrl && filePathOf(pageUrl);
  if (!own) throw new Error('only wikis opened from disk (file://) can be saved');
  const path = allowedTarget(own, wanted);
  if (!path) throw new Error(`refused to write outside the wiki's folder: ${wanted}`);

  // Backup bookkeeping per file: the number of saves, and the time of the last timed backup
  const settings = { ...DEFAULTS, ...(await api.storage.sync.get(null)) };
  const countKey = 'saves:' + path, timedKey = 'timed:' + path;
  const stored = await api.storage.local.get([countKey, timedKey]);
  const messageId = (stored[countKey] || 0) + 1;
  const now = Date.now();
  const timedBackup = settings.bstrategy === 'timed' && now - (stored[timedKey] || 0) >= Number(settings.tint) * 60000;
  await api.storage.local.set({ [countKey]: messageId, ...(timedBackup ? { [timedKey]: now } : {}) });

  const reply = await api.runtime.sendNativeMessage('timimi', {
    path, content: text, messageId,
    bpath: settings.bpath, bstrategy: settings.bstrategy, tbackup: String(timedBackup),
    tohrecent: String(settings.tohrecent), tohlevel: String(settings.tohlevel),
    psint: String(settings.psint), fint: String(settings.fint),
  });
  // This host answers {ok, path, backup, warning, error}; older ones a sentence such as
  // "Timimi host successfully saved ..." or "Timimi Host Error: ..."
  if (reply && typeof reply === 'object') {
    if (!reply.ok) throw new Error(reply.error || 'the host could not save the file');
    if (reply.warning) notify('Timimi backup FAILED', reply.warning);
    return `saved ${reply.path}` + (reply.backup ? `, backup ${reply.backup}` : '');
  }
  if (typeof reply !== 'string' || /^Timimi Host Error/i.test(reply)) throw new Error(String(reply));
  return reply;
}

function notify(title, message) {
  const icons = api.runtime.getManifest().icons || {};
  api.notifications.create({
    type: 'basic',
    title,
    iconUrl: api.runtime.getURL(Object.values(icons)[0] || ''),
    message,
  });
}

api.runtime.onMessage.addListener((request, sender, sendResponse) => {
  if (request?.type !== 'timimi-save') return false;
  save(String(request.text ?? ''), sender.url, request.path || null).then(
    message => sendResponse({ ok: true, message }),
    error => {
      const message = String(error?.message || error);
      console.error('Timimi:', message);
      notify('Timimi save FAILED', message);
      sendResponse({ ok: false, error: message });
    },
  );
  return true; // the answer comes later
});

api.action.onClicked.addListener(() => api.runtime.openOptionsPage());

api.runtime.onInstalled.addListener(details => {
  if (details.reason === 'install') api.runtime.openOptionsPage();
});
