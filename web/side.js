// The side of the page. It shows one view at a time, and moves the keyboard along.

import { canFocus } from "./dom.js";

// What it can show: the build, one look, the single items, or a drop to check.
export const BUILD = { view: "build" };
export const CHECK = { view: "check" };
// The kind and rarity are there if they decide whether these drops show, the item if it can have its own rule.
export const onLook = (look, kind = "", rarity = "", item = "") => ({ view: "look", look, kind, rarity, item });
export const onDrop = ({ dataset: { look, kind, rarity, item } }) => onLook(look, kind, rarity, item);
export const onItem = (item) => ({ view: "items", item });

/** Views are the elements by name. Draw fills the current one, and findDrop gives the drop with a look. */
export function createSide(views, draw, findDrop) {
  let current = BUILD;
  let opener = null; // where the keyboard was when the player left the build

  function show(next) {
    current = next;
    for (const [name, view] of Object.entries(views)) view.hidden = name !== next.view;
  }

  /** Puts the keyboard at the beginning of the current view. */
  function focus() {
    const view = views[current.view];
    view.querySelector(current.view === "build" ? "[name=level]:checked" : "h2").focus();
  }

  function open(next) {
    const previous = current;
    if (previous.view === "build") opener = document.activeElement;
    show(next);
    draw();
    views[next.view].scrollTop = 0;
    if (next.view !== "build") return focus();
    // The drop that the player clicked was drawn again since.
    const origin = [opener, findDrop(previous.look)].find((one) => one && canFocus(one));
    if (origin) origin.focus();
    else focus();
  }

  return { get current() { return current; }, show, open, focus };
}
