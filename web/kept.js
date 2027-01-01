// Decides which filters of the player stay safe while the page shows another one.
import { same } from "./values.js";

const MOST = 10; // far more than anyone goes back

/**
 * The filters that are safe once next replaces current, the latest one last: { reason, settings, shown }.
 * A filter that nobody changed since it was shown is not worth keeping.
 */
export function putAside(kept, { reason, current, next, defaults }) {
  if (same(current, next)) return kept;
  const latest = kept.at(-1);
  const nothingNew = !current || same(current, defaults) || same(current, latest?.shown);
  const all = nothingNew ? kept.slice(0, -1) : [...kept];
  const settings = nothingNew ? latest?.settings : current;
  if (settings) all.push({ reason, settings, shown: next });
  return all.filter((one) => !same(one.settings, next)).slice(-MOST);
}
