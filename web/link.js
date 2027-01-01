// Packs settings into a link, and reads them from one. Nothing is sent anywhere.

const START = "#s=";
const LONGEST = 20000; // far more than real settings need

function through(bytes, transform) {
  return new Response(new Blob([bytes]).stream().pipeThrough(transform));
}

/** A link to this page that contains the settings. They come after the #, which browsers never send. */
export async function makeLink(settings) {
  const packed = new Uint8Array(await through(JSON.stringify(settings), new CompressionStream("deflate-raw")).arrayBuffer());
  const code = btoa(String.fromCharCode(...packed)).replaceAll("+", "-").replaceAll("/", "_").replaceAll("=", "");
  return `${location.origin}${location.pathname}${START}${code}`;
}

/** The settings in the address, or null if there are none. Throws if the link is damaged. */
export async function takeLink() {
  const { hash } = location;
  if (!hash.startsWith(START)) return null;
  history.replaceState(null, "", location.pathname + location.search); // so a reload does not open it again
  try {
    if (hash.length > LONGEST) throw new Error("too long");
    const code = hash.slice(START.length).replaceAll("-", "+").replaceAll("_", "/");
    const packed = Uint8Array.from(atob(code), (letter) => letter.charCodeAt(0));
    return JSON.parse(await through(packed, new DecompressionStream("deflate-raw")).text());
  } catch {
    throw new Error("the link is damaged or incomplete");
  }
}
