import { hold } from './back.js';
import { h, icon, iconButton, pref, toastBar } from './util.js';
import { t } from './i18n.js';
import { pullToClose } from './pull.js';

/**
 * Opens a modal dialog. With "submit" (a label) it is a form: onSubmit may be
 * async, and the dialog stays open when it throws or returns false, so no input
 * is lost. "actions" are shown in the header, "extra" on the left of the footer.
 */
export function openDialog({ title, subtitle, body, submit, danger, cls = '', actions = [], extra, onSubmit, onClose }) {
  const dialog = h('dialog', { class: cls, 'aria-label': title });
  const close = () => dialog.close();
  const ok = submit && h('button', { type: 'submit', class: danger ? 'btn danger' : 'btn' }, submit);
  dialog.append(
    h('header', {}, iconButton('close', t('close'), close), h('div', {}, h('h2', {}, title), subtitle && h('small', {}, subtitle)), actions),
    h('div', { class: 'body' }, body));
  if (submit) dialog.append(h('footer', {}, extra, extra && h('span', { class: 'spacer' }), h('button', { type: 'button', class: 'btn plain', onclick: close }, t('cancel')), ok));
  const run = async () => {
    if (!submit) return;
    const invalid = dialog.querySelector('.body :invalid');
    if (invalid) return invalid.reportValidity();
    ok.disabled = true;
    try {
      if (await onSubmit() !== false) close();
    } finally {
      ok.disabled = false;
    }
  };
  ok?.addEventListener('click', run);
  dialog.addEventListener('keydown', e => {
    if (e.key === 'Enter' && e.target.matches('input')) { e.preventDefault(); run(); }
    e.stopPropagation(); // playback shortcuts must not react
  });
  dialog.addEventListener('click', e => { if (e.target === dialog && !submit) close(); });
  pullToClose(dialog, close);
  dialog.addEventListener('close', () => {
    hold(dialog, false);
    // The toast may live in the dialog while it is open.
    if (dialog.contains(toastBar)) document.body.append(toastBar);
    dialog.remove();
    onClose?.();
  });
  document.body.append(dialog);
  dialog.showModal();
  hold(dialog, true, close);
  if (!toastBar.hidden) dialog.append(toastBar); // the page behind is covered
  // On a phone the keyboard would cover half of the form.
  if (submit && !cls && matchMedia('(hover: hover)').matches) dialog.querySelector('.body input:not([type=checkbox]), .body select')?.focus();
  return dialog;
}

export function confirmDialog(title, text, submit = title) {
  return new Promise(resolve => {
    let answer = false;
    openDialog({
      title, submit, cls: 'confirm', danger: true, body: h('p', {}, text),
      onSubmit: () => { answer = true; },
      onClose: () => resolve(answer),
    });
  });
}

/** A part of the settings. Closed it tells its state in a line; what was open stays so on this device. */
export function section(id, symbol, title, state, ...content) {
  const open = new Set(pref.get('settings.open', ['cameras']));
  return h('details', {
    class: 'card section', open: open.has(id),
    ontoggle: e => {
      if (e.target !== e.currentTarget) return; // of a part inside
      const now = new Set(pref.get('settings.open', ['cameras']));
      if (e.target.open) now.add(id); else now.delete(id);
      pref.set('settings.open', [...now]);
    },
  }, h('summary', {}, icon(symbol), h('div', {}, h('h2', {}, title), state && h('small', {}, state))), h('div', { class: 'section-body' }, content));
}

export const field = (label, input, hint) =>
  h('div', {}, h('label', { class: 'field' }, h('span', { title: label }, label), input), hint && h('small', { class: 'hint' }, hint));

export const toggle = (label, props) =>
  h('label', { class: 'switch' }, h('input', { type: 'checkbox', ...props }), h('i'), label && h('span', {}, label));

export const select = (options, value, props = {}) => {
  const el = h('select', props, options.map(([v, text]) => h('option', { value: v }, text)));
  el.value = value;
  return el;
};
