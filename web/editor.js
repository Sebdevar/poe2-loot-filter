// The controls for a single look. They know nothing about filters.
import { element, itemChip } from "./dom.js";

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

/** Fills the editor with its controls. */
export function buildEditor(editor, { size, solid, sound, volume, beams, icons }, playable) {
  const sounds = [];
  for (let id = sound.min; id <= sound.max; id++) sounds.push({ id, label: id === 0 ? "Silent" : `Sound ${id}` });
  editor.querySelector(".controls").append(
    element("div", { className: "warnings", role: "status" }),
    element("fieldset", { name: "looks" }, element("legend", {}, "Label"),
      row("Text", color("text")),
      row("Border", color("border")),
      row("Background", color("background")),
      row("Solid", slider("solid", solid), element("output", { name: "solidValue" })),
      row("Size", slider("size", size), element("output", { name: "sizeValue" }))),
    element("fieldset", { name: "arrival" }, element("legend", {}, "When it drops"),
      row("Sound", select("sound", sounds), playable.length ? element("button", { type: "button", className: "link", name: "listen" }, "Listen") : ""),
      row("Volume", slider("volume", volume), element("output", { name: "volumeValue" })),
      row("Beam of light", select("beam", beams)),
      row("Minimap icon", select("icon", icons)),
      element("p", { className: "note" }, playable.length ? "The game may play it a little louder or softer." : "Sounds only play in the game.")),
  );
}

/**
 * Makes the editor show one look. Item is its item, if it belongs to a single one. Show says
 * what the checkbox is about; without it, other controls decide what shows.
 */
export function showLook(editor, { title, values, changed, warnings, items, shared }, { item, playable, show, level }) {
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
  const group = editor.querySelector("#groupItems");
  group.hidden = !items || level !== "expert";
  for (const chip of group.querySelectorAll(".chip")) chip.remove();
  group.append(...(items ?? []).map(itemChip));
  editor.querySelector("#treat").hidden = !item;
  editor.querySelector(".warnings").replaceChildren(...(warnings ?? []).map((text) => element("p", {}, text)));
}

/** Reads a changed control as the value the engine expects. */
export function readControl(control) {
  if (control.type === "checkbox") return control.checked;
  if (control.type === "range" || control.name === "sound") return Number(control.value);
  return control.value;
}
