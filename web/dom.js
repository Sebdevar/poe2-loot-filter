import { same } from "./values.js";

/** A button that stands for an item. */
function itemChip(name) {
  return element("button", { type: "button", className: "chip item-chip", value: name }, name);
}

/** Shows a button for each item under the heading of a group, or hides the group if there are none. */
export function showItemChips(group, names) {
  group.hidden = !names.length;
  showButtons(group, names.map(itemChip));
}

/** Gives a group these buttons only. The same ones stay as they are, and keep the keyboard. */
export function showButtons(group, buttons) {
  const old = [...group.querySelectorAll("button")];
  const html = (some) => some.map(({ outerHTML }) => outerHTML);
  if (same(html(old), html(buttons))) return;
  for (const button of old) button.remove();
  group.append(...buttons);
}

/** Shows messages, one below the other. */
export function showWarnings(box, messages) {
  box.replaceChildren(...(messages ?? []).map((text) => element("p", {}, text)));
}

/** Creates an element. Text is always added as text, never as HTML. */
export function element(tag, properties = {}, ...children) {
  const { style = {}, ...others } = properties;
  const made = Object.assign(document.createElement(tag), others);
  for (const [name, value] of Object.entries(style)) made.style.setProperty(name, value);
  made.append(...children);
  return made;
}

/** Writes text, unless it is there already: a screen reader would say it again. */
export function write(target, text) {
  if (target.textContent !== text) target.textContent = text;
}

/** Whether an element can have the keyboard. The body has it when nothing else does. */
export const canFocus = (target) => target !== document.body && !target.disabled && target.checkVisibility();

/** Whether the player types in this element. */
export const isTextField = (target) =>
  target.matches("textarea, input:not([type=checkbox], [type=radio], [type=range], [type=color], [type=file])");

/** The whole number in a field, moved inside its limits, or 0 if there is none. */
export function readNumber({ value, min, max }) {
  const wanted = Math.round(Number(value));
  return value.trim() && wanted ? Math.min(Number(max), Math.max(Number(min), wanted)) : 0;
}
