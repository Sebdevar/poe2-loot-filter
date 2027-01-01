// Builds the controls and reads them. It knows nothing about filters.
import { same } from "./values.js";
import { element, showButtons, showItemChips, showWarnings, write } from "./dom.js";

function chip(name, value, label) {
  return element("label", { className: "chip" }, element("input", { type: "checkbox", name, value }), label, element("span", { className: "goal" }));
}

const capital = (text) => text[0].toUpperCase() + text.slice(1);

/**
 * Fills the panel with the choices. Actions: setBuild, toggleGear, toggleDefence, setStep, showKind, setLevel,
 * setAccent, setText, resetText, openLook, openItem. Colours that the player drags come with a gesture.
 */
export function buildPanel(panel, options, actions) {
  const find = (selector) => panel.querySelector(selector);
  find("#characters").append(...options.characters.map(({ name }) =>
    element("button", { type: "button", className: "chip", name: "character", value: name }, name)));
  find("#weapons").append(...options.weapons.map((name) => chip("gear", name, name)));
  find("#offHands").append(...options.offHands.map((name) => chip("gear", name, name)));
  find("#defences").append(...options.defences.map(({ id, label }) => chip("defence", id, label)));
  find("#steps .note").before(...options.steps.map(({ id, label }) =>
    element("label", { className: "chip" }, element("input", { type: "radio", name: "step", value: id }), label)));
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

  panel.addEventListener("input", ({ target }) => {
    if (target.name === "gear") actions.toggleGear(target.value);
    else if (target.name === "defence") actions.toggleDefence(target.value);
    else if (target.name === "step") actions.setStep(target.value);
    else if (target.name === "kind") actions.showKind(target.value, target.checked);
    else if (target.name === "level") actions.setLevel(target.value);
    else if (target.name === "text") actions.setText(target.id.replace("text-", ""), target.value, target.id);
    else if (target.id === "accent") actions.setAccent(target.value, target.id);
  });
  panel.addEventListener("click", ({ target }) => {
    if (target.matches(".to-level")) actions.setLevel(target.value);
    else if (target.name === "character") actions.setBuild(options.characters.find(({ name }) => name === target.value));
    else if (target.matches(".swatch")) actions.setAccent(target.value);
    else if (target.id === "resetText") actions.resetText();
    else if (target.matches("#improved .link")) actions.openLook(target.value);
    else if (target.matches(".item-chip")) actions.openItem(target.value);
  });
}

/** Makes the controls show the settings. */
export function showSettings(panel, options, settings) {
  const { gear, defences, theme } = settings;
  for (const button of panel.querySelectorAll("[name=character]")) {
    const usual = options.characters.find(({ name }) => name === button.value);
    button.ariaPressed = String(same([gear, defences], [usual.gear, usual.defences]));
  }
  for (const box of panel.querySelectorAll("[name=gear]")) box.checked = gear.includes(box.value);
  for (const box of panel.querySelectorAll("[name=defence]")) {
    box.checked = defences.includes(box.value);
    box.parentElement.querySelector(".goal").textContent = defences[0] === box.value ? " (goal)" : "";
  }
  for (const swatch of panel.querySelectorAll(".swatch")) swatch.ariaPressed = String(swatch.value === theme.accent);
  panel.querySelector("#accent").value = theme.accent;
  const known = options.accents.find(({ color }) => color === theme.accent);
  write(panel.querySelector("#accentName"), known ? known.name : "your own");
  for (const { id, color } of options.text) panel.querySelector(`#text-${id}`).value = theme.text[id] ?? color;
}

const LEVELS = ["basic", "advanced", "expert"];

/** Shows only the controls of one level, and says what the player has or needs in another one. */
export function showLevel(panel, level, { beyond, missing }) {
  for (const radio of panel.querySelectorAll("[name=level]")) radio.checked = radio.value === level;
  for (const part of panel.querySelectorAll("[data-level]")) part.hidden = !part.dataset.level.split(" ").includes(level);
  const toBasic = panel.querySelector("#toBasic");
  toBasic.className = missing ? "callout" : "note";
  write(toBasic.querySelector("span"), missing ? `${missing} You can do that in Basic.` : "Your build and accent colour are in Basic.");
  const carried = panel.querySelector("#carried");
  carried.hidden = LEVELS.indexOf(beyond) <= LEVELS.indexOf(level);
  if (carried.hidden) return;
  carried.querySelector("span").textContent = `This filter also has changes from ${capital(beyond)}. They still count.`;
  carried.querySelector("button").value = beyond;
}

/** Shows how much the filter hides, or that the player has a mix of their own. */
export function showStep(panel, steps, current) {
  for (const radio of panel.querySelectorAll("[name=step]")) radio.checked = radio.value === current;
  const step = steps.find(({ id }) => id === current);
  write(panel.querySelector("#steps .note"), step?.note ?? "You have your own mix now. Picking a step replaces it.");
}

/** Shows which types of item have anything to see, apart from uniques. */
export function showKinds(panel, kinds) {
  for (const box of panel.querySelectorAll("[name=kind]")) box.checked = kinds[box.value].any;
}

/** Shows what the filter does with gear that has sockets or quality, and the looks of it. */
export function showImproved(panel, { text, looks }) {
  const note = panel.querySelector("#improved");
  note.querySelector("span").textContent = text;
  showButtons(note, looks.map(({ id, label }) => element("button", { type: "button", className: "link", value: id }, label)));
}

/** Says whether the browser remembers the filter. */
export function showSaved(panel, saved) {
  write(panel.querySelector(".saved"), saved
    ? "Your choices are saved in this browser."
    : "This browser does not save your choices. Download the filter to keep them.");
}

/** Shows the single items that the player treats differently. */
export const showChanged = (panel, names) => showItemChips(panel.querySelector(".changed-items"), names);

/** Shows what the engine says about the colours. */
export function showColorWarnings(panel, { accent, text }) {
  showWarnings(panel.querySelector("#accentWarnings"), accent);
  showWarnings(panel.querySelector("#textWarnings"), text);
}
