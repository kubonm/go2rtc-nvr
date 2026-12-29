// The back button and gesture of a phone or browser. Every window, menu, enlarged
// picture or single camera that opens gets an entry in the history of the browser, so
// going back closes the latest one instead of leaving the page. Home Assistant
// shares the history with the page, which is why its app works the same way.
//
// An entry knows how many things were open: {layer: n}. When something is closed
// in another way, its entry is left behind, too.

const open = []; // [{key, close}], the latest last
let moving = 0; // a timer while the page itself goes back
let late = false; // that took too long, but it still may happen: never go back twice
let next = null; // a view to open after that

const depth = () => history.state?.layer || 0;

/** Makes the history as deep as what is open. */
function sync() {
  if (moving) return;
  for (let n = depth(); n < open.length;) history.pushState({ layer: ++n }, '');
  const extra = depth() - open.length;
  if (extra <= 0 || late) return;
  moving = setTimeout(() => { late = true; arrived(); }, 1000); // in case the browser does not go anywhere
  history.go(-extra);
}

function arrived() {
  clearTimeout(moving);
  moving = 0;
  const hash = next;
  next = null;
  if (hash !== null) openView(hash);
  sync();
}

/** Tells that something identified by the key is open, and how the back button closes it. May be repeated. */
export function hold(key, on, close) {
  const at = open.findIndex(layer => layer.key === key);
  if (on === at >= 0) return;
  if (on) {
    open.push({ key, close });
    sync();
  } else {
    open.splice(at, 1);
    setTimeout(sync); // a menu that opens a window hands its entry over
  }
}

const routed = () => dispatchEvent(new Event('hashchange'));

/** Opens "view" or "view/argument"; the back button returns to the present one. */
export function openView(hash) {
  if (moving) { next = hash; return; }
  if ('#' + hash === location.hash) return;
  history.pushState({ layer: 0 }, '', '#' + hash);
  routed();
  sync();
}

/** Changes the address without a new entry. */
export function replaceView(hash) {
  history.replaceState({ layer: 0 }, '', '#' + hash);
  setTimeout(sync);
}

history.scrollRestoration = 'manual'; // closing a window must not scroll the page
if (history.state?.layer) history.replaceState({ layer: 0 }, ''); // reloaded with something open

addEventListener('popstate', e => {
  if (moving || late) { late = false; return arrived(); }
  if (typeof e.state?.layer !== 'number') return void setTimeout(sync); // an address typed by hand or a link
  routed(); // the view first: it knows what was open in it
  while (open.length > depth()) open.pop().close();
  sync(); // over what is not open any more
});
