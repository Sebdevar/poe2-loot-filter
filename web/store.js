// Remembers the player's filter and the state of the page in this browser.
import { same } from "./values.js";

// Other pages on the same site share this storage, so the names must be ours alone.
const PREFIX = "poe2-loot-filter:";
const CURRENT = `${PREFIX}settings`;
const KEPT = `${PREFIX}kept`; // the filters that were put aside
const LEVEL = `${PREFIX}level`; // of the page, which is no part of a filter
const AREA_LEVEL = `${PREFIX}areaLevel`; // of the drops that the player checks

function read(key) {
  try {
    return JSON.parse(localStorage.getItem(key));
  } catch {
    return null; // damaged, or the browser blocks storage
  }
}

/** Gives false if the browser refuses. Without storage the page still works, it only forgets. */
function write(key, value) {
  try {
    if (value === null) localStorage.removeItem(key);
    else localStorage.setItem(key, JSON.stringify(value));
    return true;
  } catch {
    return false;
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
adoptOldNames();

export const loadSettings = () => read(CURRENT);
/** What was put aside, as kept.js made it. Earlier versions kept one filter, not a list. */
export const loadKept = () => [read(KEPT) ?? []].flat().filter((one) => one?.settings);
/**
 * Saves all or nothing, and says whether it did: a new filter must not take the place of one that
 * could not be put aside.
 */
export function saveFilter({ settings, kept }) {
  const before = read(KEPT);
  if (!write(KEPT, kept.length ? kept : null)) return false;
  if (write(CURRENT, settings)) return true;
  write(KEPT, before);
  return false;
}
export const loadLevel = () => read(LEVEL) ?? "basic";
export const saveLevel = (level) => write(LEVEL, level);
export const loadAreaLevel = () => read(AREA_LEVEL) ?? 65;
export const saveAreaLevel = (level) => write(AREA_LEVEL, level);
