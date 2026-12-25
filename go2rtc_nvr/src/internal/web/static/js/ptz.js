// Turning cameras, and their other controls, through the entities of the Home
// Assistant integration "Tapo: Cameras Control". The page asks Home Assistant
// itself, with the rights of the user who is signed in there, so the NVR needs no
// access to it.
import { hass } from './ha.js';
import { state } from './state.js';
import { guessCamera } from './tapo.js';

const MOVE = /^button\.(.+)_move_(up|down|left|right)$/, PRIVACY = /^switch\.(.+)_privacy$/;
export const STEPS = [5, 15, 45]; // degrees

/** Tapo cameras in Home Assistant: [{key, name, moves, ...}]; moves is empty when it cannot turn. */
function devices() {
  const ha = hass();
  if (!ha?.states) return [];
  const found = new Map();
  for (const id of Object.keys(ha.states)) {
    const [, key, way] = MOVE.exec(id) || PRIVACY.exec(id) || [];
    const { platform = 'tapo_control', device_id: device } = ha.entities?.[id] || {};
    if (!key || platform !== 'tapo_control') continue;
    if (!found.has(key)) {
      const info = ha.devices?.[device];
      found.set(key, { key, device, name: info?.name_by_user || info?.name || key, moves: {} });
    }
    if (way) found.get(key).moves[way] = id;
  }
  return [...found.values()];
}

export const turnables = () => devices().filter(x => Object.keys(x.moves).length > 0);

/** What turns the camera, chosen in its settings or found by the name, or null. */
export function turnable(cam) {
  return !cam || cam.ptz === 'off' ? null : pick(cam, turnables());
}

function pick(cam, all) {
  if (cam.ptz && cam.ptz !== 'off') return all.find(x => x.key === cam.ptz) || null;
  return all.find(x => guessCamera(x.key, state.cameras) === cam.id) || null;
}

const entity = id => hass()?.states[id];
const presetsOf = target => entity(`select.${target.key}_move_to_preset`);
const call = (domain, service, data) => hass().callService(domain, service, data);

/** The camera entity of the device, which its services want. */
function cameraOf(target) {
  const { states, entities = {} } = hass();
  return Object.keys(states).find(id => id.startsWith('camera.') && (target.device ? entities[id]?.device_id === target.device : id.startsWith(`camera.${target.key}`)));
}

/** Not while the lens is covered or the camera is offline. */
export const canTurn = target => Object.values(target.moves).some(id => entity(id)?.state !== 'unavailable');
export const turn = (target, way) => target.moves[way] && call('button', 'press', { entity_id: target.moves[way] });

export const positions = target => presetsOf(target)?.attributes.options || [];
export const goTo = (target, option) => call('select', 'select_option', { entity_id: `select.${target.key}_move_to_preset`, option });
export const canSave = target => !!presetsOf(target) && !!cameraOf(target);
export const savePosition = (target, name) => call('tapo_control', 'save_preset', { entity_id: cameraOf(target), name });
export const deletePosition = (target, preset) => call('tapo_control', 'delete_preset', { entity_id: cameraOf(target), preset });

/** Degrees of one step, or undefined when it cannot be set. */
export const step = target => { const angle = entity(`number.${target.key}_movement_angle`); return angle && Number(angle.state); };
export const setStep = (target, value) => call('number', 'set_value', { entity_id: `number.${target.key}_movement_angle`, value });

// --- Privacy, night vision, light and siren ---

const usable = id => { const e = entity(id); return e && e.state !== 'unavailable' ? e : null; };

/** What else the camera has: {privacy, siren, lights, night}, each with functions that change it. */
export function controls(cam) {
  const target = cam && pick(cam, devices());
  if (!target) return null;
  const { states, entities = {} } = hass(), { key, device } = target;
  const onOff = id => usable(id) && {
    id, on: states[id].state === 'on', name: states[id].attributes.friendly_name || id,
    set: (on, data = {}) => call(id.split('.')[0], on ? 'turn_on' : 'turn_off', { entity_id: id, ...data }),
  };
  const choice = id => usable(id) && {
    options: states[id].attributes.options || [], now: states[id].state,
    set: option => call('select', 'select_option', { entity_id: id, option }),
  };
  const mine = id => (device && entities[id] ? entities[id].device_id === device : id.split('.')[1].startsWith(key + '_'));
  const out = {
    privacy: onOff(`switch.${key}_privacy`), siren: onOff(`siren.${key}_siren`),
    lights: Object.keys(states).filter(id => id.startsWith('light.') && mine(id)).map(onOff).filter(Boolean),
    night: ['night_vision_switching', 'night_vision'].map(name => choice(`select.${key}_${name}`)).filter(x => x?.options.length > 1),
  };
  return out.privacy || out.siren || out.lights.length || out.night.length ? out : null;
}
