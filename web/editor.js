// The controls for a single look. They know nothing about filters.
import { element, showItemChips, showWarnings } from "./dom.js";

const DRAGGED = ["range", "color"]; // types of control

function row(label, control, output = "") {
  return element("label", { className: "row" }, element("span", {}, label), control, output);
}

function color(name) {
  return element("input", { type: "color", name });
}

function slider(name, { min, max }) {
  return element("input", { type: "range", name, min, max });
}

function select(name, choices) {
  return element("select", { name }, ...choices.map(({ id, label }) => element("option", { value: id }, label)));
}

/**
 * Fills the editor with its controls. Actions: show, change, listen, reset, seeMore, openItem, treatItem,
 * openShared, openLevels. Change gets a gesture for controls that the player drags.
 */
export function buildEditor(editor, { size, solid, sound, volume, beams, icons }, playable, actions) {
  const sounds = [];
  for (let id = sound.min; id <= sound.max; id++) sounds.push({ id, label: id === 0 ? "Silent" : `Sound ${id}` });
  editor.querySelector(".controls").append(
    element("div", { className: "warnings", role: "status" }),
    element("fieldset", { name: "looks" }, element("legend", {}, "Label"),
      row("Text", color("text")),
      row("Border", color("border")),
      row("Background", color("background")),
      row("How solid", slider("solid", solid), element("output", { name: "solidValue" })),
      row("Size", slider("size", size), element("output", { name: "sizeValue" }))),
    element("fieldset", { name: "arrival" }, element("legend", {}, "When it drops"),
      row("Sound", select("sound", sounds), playable.length ? element("button", { type: "button", className: "link", name: "listen" }, "Listen") : ""),
      row("Volume", slider("volume", volume), element("output", { name: "volumeValue" })),
      row("Beam of light", select("beam", beams)),
      row("Minimap icon", select("icon", icons)),
      element("p", { className: "note" }, playable.length ? "The game may play it a little louder or softer." : "Sounds only play in the game.")),
  );
  editor.addEventListener("input", ({ target }) => {
    if (target.name === "show") actions.show(target.checked);
    else actions.change({ [target.name]: readControl(target) }, DRAGGED.includes(target.type) ? target.name : "");
  });
  // When the player lets go of the slider, not at every step.
  editor.addEventListener("change", ({ target }) => {
    if (target.name === "sound" || target.name === "volume") actions.listen();
  });
  editor.addEventListener("click", ({ target }) => {
    if (target.name === "listen") actions.listen();
    else if (target.name === "advanced") actions.seeMore();
    else if (target.name === "reset") actions.reset();
    else if (target.matches(".item-chip")) actions.openItem(target.value);
    else if (target.id === "treat") actions.treatItem();
    else if (target.id === "sharedLook") actions.openShared(target.value);
    else if (target.id === "byLevel") actions.openLevels();
  });
}

/**
 * Makes the editor show one look. Item is the one that the player can treat differently, if any. Show says
 * what the checkbox is about; without it, other controls decide what shows. Kind is what its levels are about, if any.
 */
export function showLook(editor, { title, values, changed, warnings, items, shared }, { item, kind, playable, show, level }) {
  const controls = editor.elements;
  editor.querySelector("h2").textContent = title;
  for (const [name, value] of Object.entries(values)) {
    if (name !== "show") controls[name].value = value;
  }
  controls.solidValue.value = `${values.solid}%`;
  controls.sizeValue.value = values.size;
  controls.volumeValue.value = values.volume;
  const visible = show?.checked ?? true;
  controls.show.checked = visible;
  controls.show.parentElement.hidden = !show;
  editor.querySelector("#showLabel").textContent = show?.label ?? "";
  const basic = level === "basic";
  editor.querySelector("#moreLooks").hidden = !basic;
  editor.querySelector(".controls").hidden = controls.reset.hidden = basic;
  const all = editor.querySelector("#sharedLook");
  all.hidden = basic || !shared;
  if (shared) Object.assign(all, { value: shared.id, textContent: `Change all of these at once: ${shared.label}` });
  controls.looks.disabled = controls.arrival.disabled = !visible;
  controls.volume.disabled = values.sound === 0;
  if (controls.listen) controls.listen.disabled = !playable.includes(values.sound);
  controls.reset.disabled = !changed;
  showItemChips(editor.querySelector("#groupItems"), level === "expert" && items || []);
  const byLevel = editor.querySelector("#byLevel");
  byLevel.hidden = !kind;
  byLevel.textContent = `Hide ${kind.toLowerCase()} by level`;
  const treat = editor.querySelector("#treat");
  treat.hidden = !item;
  treat.textContent = `Treat ${item} differently`;
  showWarnings(editor.querySelector(".warnings"), warnings);
}

/** Reads a changed control as the value the engine expects. */
function readControl(control) {
  if (control.type === "checkbox") return control.checked;
  if (control.type === "range" || control.name === "sound") return Number(control.value);
  return control.value;
}
