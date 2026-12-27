// The dashboard card for Home Assistant. This small part becomes a dashboard
// resource, see js/dashboard.js. It opens a session of the add-on and shows
// card.html in a frame, so that the card is updated together with the add-on.
(() => {
  const SLUG = '__SLUG__', PANEL = '__PANEL__', TAG = 'nvr-go2rtc-card';
  if (customElements.get(TAG)) return;
  let hass, base, session, cards = 0;

  const older = (endpoint, method, data) => hass.callWS({ type: 'supervisor/api', endpoint, method, data });
  const keep = () => { document.cookie = `ingress_session=${session};path=/api/hassio_ingress/;SameSite=Strict${location.protocol === 'https:' ? ';Secure' : ''}`; };
  const start = async () => {
    ({ session } = await hass.callWS({ type: 'supervisor/ingress/session', slug: SLUG }).catch(() => older('/ingress/session', 'post')));
    keep();
  };
  const open = () => base ??= (async () => {
    await start();
    const info = await hass.callWS({ type: 'supervisor/ingress/info', slug: SLUG }).catch(() => older(`/addons/${SLUG}/info`, 'get'));
    return info.ingress_url.replace(/\/?$/, '/');
  })().catch(err => { base = null; throw err; });
  const extend = async () => {
    if (!session || !cards || document.hidden) return;
    try {
      await hass.callWS({ type: 'supervisor/ingress/validate_session', session }).catch(() => older('/ingress/validate_session', 'post', { session }));
      keep();
    } catch {
      await start().catch(() => {});
    }
  };
  setInterval(extend, 60000);
  document.addEventListener('visibilitychange', extend);

  customElements.define(TAG, class extends HTMLElement {
    setConfig(config) { this.config = config; if (this.frame) this.show(); }
    set hass(value) { hass = value; if (!this.frame) this.show(); }
    connectedCallback() { cards++; this.show(); }
    disconnectedCallback() { cards--; this.replaceChildren(); this.frame = null; }
    getCardSize() { return 6; }
    getGridOptions() { return { columns: 12, min_columns: 6, rows: 'auto' }; }
    static getStubConfig() { return { camera: '', events: 6 }; }
    static getConfigElement() { return document.createElement(TAG + '-editor'); }

    async show() {
      if (!hass || !this.config || !this.isConnected || (this.busy && !this.frame)) return;
      this.busy = true;
      try {
        const src = `${await open()}card.html?${new URLSearchParams({ camera: this.config.camera || '', events: this.config.events ?? 6 })}`;
        if (!this.isConnected) { this.busy = false; return; }
        if (!this.frame) {
          this.frame = Object.assign(document.createElement('iframe'), { allow: 'autoplay; fullscreen', style: 'display:block;width:100%;border:0;aspect-ratio:16/9;border-radius:inherit' });
          this.frame.addEventListener('nvr-open', e => {
            history.pushState(null, '', PANEL + e.detail);
            dispatchEvent(new CustomEvent('location-changed', { detail: { replace: false } }));
          });
          const card = document.createElement('ha-card');
          card.style.overflow = 'hidden';
          card.append(this.frame);
          this.replaceChildren(card);
        }
        if (this.frame.getAttribute('src') !== src) this.frame.src = src;
      } catch {
        // The add-on may be starting, and every change in Home Assistant would ask again.
        setTimeout(() => { this.busy = false; this.show(); }, 10000);
        return;
      }
      this.busy = false;
    }
  });

  const TEXTS = {
    en: { camera: 'Camera', events: 'Number of events', all: 'All cameras' },
    sk: { camera: 'Kamera', events: 'Počet udalostí', all: 'Všetky kamery' },
    cs: { camera: 'Kamera', events: 'Počet událostí', all: 'Všechny kamery' },
    de: { camera: 'Kamera', events: 'Anzahl der Ereignisse', all: 'Alle Kameras' },
  };
  const texts = () => TEXTS[/^(sk|cs|de)\b/.exec(hass.language)?.[1]] || TEXTS.en;

  customElements.define(TAG + '-editor', class extends HTMLElement {
    setConfig(config) { this.config = config; this.show(); }
    set hass(value) { hass = value; this.show(); }
    async show() {
      if (!hass || !this.config) return;
      if (!this.form) {
        this.form = document.createElement('ha-form');
        this.form.computeLabel = field => texts()[field.name];
        this.form.addEventListener('value-changed', e => {
          e.stopPropagation();
          this.dispatchEvent(new CustomEvent('config-changed', { detail: { config: { ...this.config, ...e.detail.value } }, bubbles: true, composed: true }));
        });
        this.append(this.form);
        const cameras = await open().then(url => fetch(url + 'api/cameras')).then(res => res.json()).then(res => res.cameras, () => []);
        this.form.schema = [
          { name: 'camera', selector: { select: { mode: 'dropdown', options: [{ value: '', label: texts().all }, ...cameras.filter(c => c.enabled).map(c => ({ value: c.id, label: c.name }))] } } },
          { name: 'events', selector: { number: { min: 0, max: 12, mode: 'box' } } },
        ];
      }
      this.form.hass = hass;
      this.form.data = { camera: '', events: 6, ...this.config };
    }
  });

  (window.customCards ||= []).push({ type: TAG, name: 'NVR (go2rtc)', description: 'Live picture with the latest events', preview: false });
})();
