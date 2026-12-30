// Builds the controls and reads them. It knows nothing about filters.
import { element } from "./dom.js";

function chip(name, value, label) {
  return element("label", { className: "chip" }, element("input", { type: "checkbox", name, value }), label, element("span", { className: "goal" }));
}

const capital = (text) => text[0].toUpperCase() + text.slice(1);

/** Fills the panel with the choices, and shows it. */
export function buildPanel(panel, options) {
  const find = (selector) => panel.querySelector(selector);
  find("#weapons").append(...options.weapons.map((name) => chip("gear", name, name)));
  find("#offHands").append(...options.offHands.map((name) => chip("gear", name, name)));
  find("#defences").append(...options.defences.map(({ id, label }) => chip("defence", id, label)));
  find("#accents .accents").append(
    ...options.accents.map(({ name, color }) => element("button", {
      type: "button", className: "swatch", title: capital(name), ariaLabel: capital(name), value: color, style: { background: color },
    })),
    element("label", {}, element("input", { type: "color", id: "accent" }), "Your own"),
  );
  find("#texts .texts").append(...options.text.map(({ id, label }) =>
    element("label", {}, element("input", { type: "color", name: "text", id: `text-${id}` }), label)));
  find("#hide .note").before(...options.hide.map(({ id, label }) =>
    element("label", { className: "check" }, element("input", { type: "radio", name: "hide", value: id }), label)));
  find("#data").textContent = options.data;
  panel.hidden = false;
}

/** Makes the controls show the settings. */
export function showSettings(panel, options, settings) {
  const { gear, defences, theme } = settings;
  for (const box of panel.querySelectorAll("[name=gear]")) box.checked = gear.includes(box.value);
  for (const box of panel.querySelectorAll("[name=defence]")) {
    box.checked = defences.includes(box.value);
    box.parentElement.querySelector(".goal").textContent = defences[0] === box.value ? " (goal)" : "";
  }
  for (const swatch of panel.querySelectorAll(".swatch")) swatch.ariaPressed = String(swatch.value === theme.accent);
  panel.querySelector("#accent").value = theme.accent;
  for (const { id, color } of options.text) panel.querySelector(`#text-${id}`).value = theme.text[id] ?? color;
  for (const radio of panel.querySelectorAll("[name=hide]")) radio.checked = radio.value === settings.hide;
}

/** Shows what the engine says about the settings. */
export function showPreview(panel, { summary, missing, warnings }) {
  panel.querySelector("#summary").textContent = missing || summary;
  for (const [id, messages] of [["accentWarnings", warnings.accent], ["textWarnings", warnings.text]]) {
    panel.querySelector(`#${id}`).replaceChildren(...(messages ?? []).map((text) => element("p", {}, text)));
  }
}
