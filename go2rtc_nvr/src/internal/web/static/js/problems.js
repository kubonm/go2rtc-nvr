// Errors in words that say where to look. The NVR reports what Go and go2rtc
// said, which is of use only in the state of the camera.
import { t } from './i18n.js';

const KNOWN = [
  // go2rtc has answered, so the rest of its message is about the camera.
  [/^go2rtc HTTP 401/, 'err_password'],
  [/^go2rtc HTTP 404/, 'err_stream'],
  [/^go2rtc HTTP|stalled|EOF|init segment|codec|keyframe|not available/i, 'err_camera'],
  [/too slow/i, 'err_slow_disk'],
  [/no space|disk (is )?full|not enough space/i, 'err_full'],
  [/^motion detection/i, 'err_snapshot'],
  [/dial tcp|connection|connectex|no such host|timeout|deadline|unreachable|x509|tls:/i, 'err_go2rtc'],
];

/** What is wrong, for people, or '' without an error. */
export const problem = error => (error ? t(KNOWN.find(([pattern]) => pattern.test(error))?.[1] || 'err_other') : '');
