// Service worker of the installed app. Everything comes from the NVR, as in a
// browser; only when it cannot be reached, a page of our own says so.
const CACHE = 'nvr-2', PAGE = 'offline.html';

self.addEventListener('install', e => {
  e.waitUntil(caches.open(CACHE).then(cache => cache.add(new Request(PAGE, { cache: 'reload' }))).then(() => self.skipWaiting()));
});
self.addEventListener('activate', e => {
  e.waitUntil(caches.keys().then(keys => Promise.all(keys.filter(key => key.startsWith('nvr-') && key !== CACHE).map(key => caches.delete(key)))).then(() => self.clients.claim()));
});
self.addEventListener('fetch', e => {
  if (e.request.mode !== 'navigate') return; // video, data and scripts go their usual way
  e.respondWith(fetch(e.request).catch(async err => {
    const page = await caches.match(PAGE);
    if (!page) throw err;
    return page;
  }));
});
