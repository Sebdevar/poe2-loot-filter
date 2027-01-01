// The player's filter: what it is now, what it was before, and the ones that are put aside.
import { createHistory } from "./history.js";
import { putAside } from "./kept.js";
import { takeLink } from "./link.js";
import * as store from "./store.js";

/** The filter to begin with: from a link, from the last visit, or the defaults. Linked says if it was a link. */
export async function firstFilter(ask, defaults) {
  const kept = store.loadKept();
  let mine = null;
  let problem = "";
  try {
    const saved = store.loadSettings();
    if (saved) mine = ask("restore", saved);
  } catch (error) {
    problem = `Your saved filter could not be opened: ${error.message}.`;
  }
  try {
    const linked = await takeLink();
    if (linked) {
      const settings = ask("restore", linked);
      const first = { settings, kept: putAside(kept, { reason: "link", current: mine, next: settings, defaults }) };
      return { first, linked: true, saved: store.saveFilter(first), problem };
    }
  } catch (error) {
    problem = `The link could not be opened: ${error.message}.`;
  }
  return { first: { settings: mine ?? defaults, kept }, saved: true, problem };
}

/** Starts with what firstFilter gave. Every change is saved and can be undone. Afterwards it calls changed. */
export function startSession({ first, saved }, defaults, changed) {
  const history = createHistory(first);

  function arrive() {
    saved = store.saveFilter(history.present);
    changed();
  }
  function go(next, gesture) {
    history.record({ ...history.present, ...next }, gesture);
    arrive();
  }
  const withoutLatest = () => history.present.kept.slice(0, -1);

  return {
    get settings() { return history.present.settings; },
    /** The latest filter that was put aside, if any. */
    get kept() { return history.present.kept.at(-1); },
    /** Whether the browser will still have the filter at the next visit. */
    get saved() { return saved; },
    get canUndo() { return history.canUndo; },
    get canRedo() { return history.canRedo; },
    /** Changes some settings. Changes with the same gesture are one step, until settle. */
    change(changes, gesture) { go({ settings: { ...history.present.settings, ...changes } }, gesture); },
    /** Shows another filter, and puts the current one aside. */
    replace(reason, next) {
      const { settings: current, kept } = history.present;
      go({ settings: next, kept: putAside(kept, { reason, current, next, defaults }) });
    },
    takeBack(settings) { go({ settings, kept: withoutLatest() }); },
    forgetKept() { go({ kept: withoutLatest() }); },
    settle: history.settle,
    undo() {
      history.undo();
      arrive();
    },
    redo() {
      history.redo();
      arrive();
    },
  };
}
