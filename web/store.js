// Remembers settings in this browser, and packs them into links. Nothing is sent anywhere.

// Other pages on the same site share this storage, so the names must be ours alone.
const PREFIX = "poe2-loot-filter:";
const CURRENT = `${PREFIX}settings`;
const KEPT = `${PREFIX}kept`; // the player's own settings, while they look at others
const LEVEL = `${PREFIX}level`; // of the page, which is no part of a filter
const LINK = "#s=";
const MAX_LINK = 20000; // far more than real settings need

function read(key) {
  try {
    return JSON.parse(localStorage.getItem(key));
  } catch {
    return null; // damaged, or the browser blocks storage
  }
}

function write(key, value) {
  try {
    if (value === null) localStorage.removeItem(key);
    else localStorage.setItem(key, JSON.stringify(value));
  } catch {
    // Without storage the page still works, it only forgets.
  }
}

/** Moves what the first version saved under names that any page could use. */
function adoptOldNames() {
  const old = read("settings");
  if (read(CURRENT) || !Array.isArray(old?.gear) || !old.theme) return; // nothing there, or not ours
  write(CURRENT, old);
  const kept = read("kept");
  if (kept?.settings) write(KEPT, kept);
  if (!same(read(CURRENT), old)) return; // the browser refused to save it
  write("settings", null);
  if (kept?.settings) write("kept", null);
}

export function loadSettings() {
  adoptOldNames();
  return read(CURRENT);
}
export const loadLevel = () => read(LEVEL) ?? "basic";
export const saveLevel = (level) => write(LEVEL, level);
export const saveSettings = (settings) => write(CURRENT, settings);

const same = (one, other) => JSON.stringify(one) === JSON.stringify(other);

/** What was put aside: { reason, settings, shown }, or null. */
export const loadKept = () => read(KEPT);

/** Puts the current settings aside before showing others, unless that would lose something better. */
export function keepBefore(reason, current, next, defaults) {
  if (!current || same(current, next) || same(current, defaults)) return;
  const kept = read(KEPT);
  if (kept?.reason === "link") return; // the player's own filter, from before they looked at someone else's
  // If the current settings are only what was shown last, what was there before is still the one to keep.
  const settings = kept && same(kept.shown, current) ? kept.settings : current;
  write(KEPT, { reason, settings, shown: next });
}
export const forgetKept = () => write(KEPT, null);

function through(bytes, transform) {
  return new Response(new Blob([bytes]).stream().pipeThrough(transform));
}

/** A link to this page that contains the settings. They come after the #, which browsers never send. */
export async function makeLink(settings) {
  const packed = new Uint8Array(await through(JSON.stringify(settings), new CompressionStream("deflate-raw")).arrayBuffer());
  const code = btoa(String.fromCharCode(...packed)).replaceAll("+", "-").replaceAll("/", "_").replaceAll("=", "");
  return `${location.origin}${location.pathname}${LINK}${code}`;
}

/** The settings in the address, or null if there are none. Throws if the link is damaged. */
export async function takeLink() {
  const { hash } = location;
  if (!hash.startsWith(LINK)) return null;
  history.replaceState(null, "", location.pathname + location.search); // so a reload does not open it again
  try {
    if (hash.length > MAX_LINK) throw new Error("too long");
    const code = hash.slice(LINK.length).replaceAll("-", "+").replaceAll("_", "/");
    const packed = Uint8Array.from(atob(code), (letter) => letter.charCodeAt(0));
    return JSON.parse(await through(packed, new DecompressionStream("deflate-raw")).text());
  } catch {
    throw new Error("the link is damaged or incomplete");
  }
}
