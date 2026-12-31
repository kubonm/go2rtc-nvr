// Dropdown menus and other popovers, like ha-dropdown.
import { hold } from './back.js';
import { h, icon } from './util.js';

let current = null;

/** Shows node next to the anchor. Returns a function that closes it. */
export function openPopover(anchor, node) {
  const again = current?.anchor === anchor;
  current?.close();
  if (again) return () => {}; // a second click only closes it
  node.classList.add('popover');
  node.popover = 'manual';
  // Everything outside of an open modal dialog is inert.
  (anchor.closest('dialog') || document.fullscreenElement || document.body).append(node);
  node.showPopover();

  const a = anchor.getBoundingClientRect(), n = node.getBoundingClientRect(), gap = 8;
  const below = a.bottom + n.height + gap < innerHeight || a.top < n.height + gap;
  node.style.left = Math.max(gap, Math.min(innerWidth - n.width - gap, a.left + n.width + gap > innerWidth ? a.right - n.width : a.left)) + 'px';
  node.style.top = Math.max(gap, below ? Math.min(a.bottom + 4, innerHeight - n.height - gap) : a.top - n.height - 4) + 'px';
  node.classList.add('in', below ? 'below' : 'above'); // only now, as it would change the size
  anchor.setAttribute('aria-expanded', 'true');

  const outside = e => { if (!node.contains(e.target) && !anchor.contains(e.target)) close(); };
  const keys = e => {
    if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); close(); anchor.focus(); }
  };
  const close = () => {
    if (current?.node !== node) return;
    current = null;
    hold(node, false);
    anchor.setAttribute('aria-expanded', 'false');
    removeEventListener('pointerdown', outside, true);
    removeEventListener('keydown', keys, true);
    removeEventListener('blur', close);
    node.remove();
  };
  current = { anchor, node, close };
  hold(node, true, close);
  addEventListener('pointerdown', outside, true);
  addEventListener('keydown', keys, true);
  addEventListener('blur', close); // a click into the sidebar of Home Assistant
  return close;
}

let spot = null; // where the mouse was
/**
 * A right click on an element inside of root opens its menu at the pointer. open(el, anchor, e)
 * does that; a finger that is held has another meaning. Without a menu there is the one of the browser.
 */
export function rightClick(root, selector, open) {
  root.addEventListener('contextmenu', e => {
    const el = e.target.closest(selector);
    if (!el || !root.contains(el) || e.defaultPrevented || e.target.closest('input, textarea, select') || (e.pointerType ? e.pointerType !== 'mouse' : !matchMedia('(hover: hover)').matches)) return;
    spot?.remove();
    spot = h('i', { class: 'spot-anchor', style: `left:${e.clientX}px;top:${e.clientY}px` });
    (el.closest('dialog') || document.fullscreenElement || document.body).append(spot);
    if (open(el, spot, e) !== false) e.preventDefault();
  });
}

/**
 * Items: {icon, label, run, more, checked, danger, disabled, href}, '-' for a divider
 * or a falsy value that is left out. more are the items of the next menu.
 */
export function openMenu(anchor, items) {
  let close = () => {};
  // Left out items must not leave dividers without anything between them.
  items = items.filter(Boolean).filter((item, i, all) => item !== '-' || (i > 0 && all[i - 1] !== '-' && i < all.length - 1));
  const menu = h('div', { class: 'menu', role: 'menu' }, items.map(item => {
    if (item === '-') return h('hr');
    const props = {
      class: 'menu-item' + (item.danger ? ' danger' : ''),
      role: item.checked === undefined ? 'menuitem' : 'menuitemcheckbox',
      'aria-checked': item.checked === undefined ? null : String(item.checked),
      onclick: () => { close(); if (item.more) openMenu(anchor, item.more); else item.run?.(); },
    };
    const content = [item.icon && icon(item.icon), h('span', {}, item.label), item.checked && icon('check'), item.more && icon('right')];
    return item.href
      ? h('a', { ...props, href: item.href, download: '' }, content)
      : h('button', { ...props, type: 'button', disabled: item.disabled }, content);
  }));
  menu.addEventListener('keydown', e => {
    const step = { ArrowDown: 1, ArrowUp: -1 }[e.key];
    if (!step) return;
    e.preventDefault(); e.stopPropagation();
    const all = [...menu.querySelectorAll('.menu-item:not(:disabled)')];
    all[(all.indexOf(document.activeElement) + step + all.length) % all.length].focus();
  });
  close = openPopover(anchor, menu);
  if (menu.isConnected) menu.querySelector('.menu-item:not(:disabled)')?.focus({ preventScroll: true, focusVisible: false });
}
