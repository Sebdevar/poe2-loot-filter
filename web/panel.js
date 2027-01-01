// Builds the controls and reads them. It knows nothing about filters.
import { element } from "./dom.js";

function chip(name, value, label) {
  return element("label", { className: "chip" }, element("input", { type: "checkbox", name, value }), label, element("span", { className: "goal" }));
}

const capital = (text) => text[0].toUpperCase() + text.slice(1);

/** Fills the panel with the choices. */
export function buildPanel(panel, options) {
  const find = (selector) => panel.querySelector(selector);
  find("#weapons").append(...options.weapons.map((name) => chip("gear", name, name)));
  find("#offHands").append(...options.offHands.map((name) => chip("gear", name, name)));
  find("#defences").append(...options.defences.map(({ id, label }) => chip("defence", id, label)));
  find("#kinds .note").before(...options.kinds.filter(({ gear }) => !gear).map(({ id, label }) => chip("kind", id, label)));
  find("#accents .accents").append(
    ...options.accents.map(({ name, color }) => element("button", {
      type: "button", className: "swatch", title: capital(name), ariaLabel: capital(name), value: color, style: { background: color },
    })),
    element("label", {}, element("input", { type: "color", id: "accent" }), "Your own"),
  );
  find("#texts .texts").append(...options.text.map(({ id, label }) =>
    element("label", {}, element("input", { type: "color", name: "text", id: `text-${id}` }), label)));
  find("#data").textContent = options.data;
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
}

const LEVELS = ["basic", "advanced", "expert"];

/** Shows only the controls of one level, and says when a later one has changes too. */
export function showLevel(panel, level, beyond) {
  for (const radio of panel.querySelectorAll("[name=level]")) radio.checked = radio.value === level;
  for (const part of panel.querySelectorAll("[data-level]")) part.hidden = !part.dataset.level.split(" ").includes(level);
  const carried = panel.querySelector("#carried");
  carried.hidden = LEVELS.indexOf(beyond) <= LEVELS.indexOf(level);
  if (carried.hidden) return;
  carried.querySelector("span").textContent = `You also made changes in ${capital(beyond)}. They still count.`;
  carried.querySelector("button").value = beyond;
}

/** Shows which types of item have anything to see, apart from uniques. */
export function showKinds(panel, kinds) {
  for (const box of panel.querySelectorAll("[name=kind]")) box.checked = kinds[box.value].any;
}

/** Shows what the engine says about the colours. */
export function showWarnings(panel, warnings) {
  for (const [id, messages] of [["accentWarnings", warnings.accent], ["textWarnings", warnings.text]]) {
    panel.querySelector(`#${id}`).replaceChildren(...(messages ?? []).map((text) => element("p", {}, text)));
  }
}
