// The Undo and Redo buttons, and their keys.
import { isTextField } from "./dom.js";

function wantedBy({ ctrlKey, metaKey, altKey, shiftKey, key }) {
  if (!(ctrlKey || metaKey) || altKey) return "";
  const letter = key.toLowerCase();
  if (letter === "z") return shiftKey ? "redo" : "undo";
  return letter === "y" ? "redo" : "";
}

/** Connects the buttons and the keys to actions.undo and actions.redo. */
export function buildUndo(bar, actions) {
  for (const name of ["undo", "redo"]) bar.querySelector(`#${name}`).addEventListener("click", actions[name]);
  let before = ""; // what was in the field when the player came to it
  document.addEventListener("focusin", ({ target }) => { before = target.value; });
  document.addEventListener("keydown", (event) => {
    const { target } = event;
    const wanted = wantedBy(event);
    // The browser undoes what was typed in a field. In an untouched one it would undo the field before it.
    if (!wanted || (isTextField(target) && target.value !== before)) return;
    event.preventDefault();
    actions[wanted]();
    before = target.value;
  });
}

export function showUndo(bar, { canUndo, canRedo }) {
  const undo = bar.querySelector("#undo");
  const redo = bar.querySelector("#redo");
  const used = [undo, redo].find((button) => button === document.activeElement);
  undo.disabled = !canUndo;
  redo.disabled = !canRedo;
  // A disabled button loses the keyboard, and then the player has to start at the top of the page.
  if (used?.disabled) (used === undo ? redo : undo).focus();
}
