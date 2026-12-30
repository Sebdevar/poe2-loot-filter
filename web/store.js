// Remembers settings in this browser, and packs them into links. Nothing is sent anywhere.

const CURRENT = "settings";
const KEPT = "kept"; // the player's own settings, while they look at others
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

export const loadSettings = () => read(CURRENT);
export const saveSettings = (settings) => write(CURRENT, settings);

/** What was put aside: { reason, settings }, or null. */
export const loadKept = () => read(KEPT);
export const keep = (reason, settings) => write(KEPT, { reason, settings });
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
