// Keeps the settings, and connects the controls to the engine and the drawing.
import { loadEngine } from "./engine.js";
import { drawDrops } from "./ground.js";
import { buildPanel, showPreview, showSettings } from "./panel.js";

const ground = document.querySelector("#ground");
const drops = document.querySelector("#drops");
const panel = document.querySelector("#panel");
const result = document.querySelector("#result");

function toggle(list, value) {
  return list.includes(value) ? list.filter((other) => other !== value) : [...list, value];
}

function save({ name, text }) {
  const url = URL.createObjectURL(new Blob([text], { type: "application/octet-stream" }));
  Object.assign(document.createElement("a"), { href: url, download: name }).click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

function start(ask) {
  const options = ask("options");
  let settings = { ...options.start, theme: { ...options.start.theme, text: {} } };
  let preview;

  function draw() {
    const view = document.querySelector("[name=view]:checked").value;
    drawDrops(drops, preview.drops, {
      loose: view === "loose", showHidden: document.querySelector("#hidden").checked, hint: preview.missing,
    });
  }

  function change(changes) {
    settings = { ...settings, ...changes };
    preview = ask("preview", settings);
    // The page wears the player's accent too.
    document.documentElement.style.setProperty("--accent", settings.theme.accent);
    showSettings(panel, options, settings);
    showPreview(panel, preview);
    result.textContent = "";
    draw();
  }
  const changeTheme = (changes) => change({ theme: { ...settings.theme, ...changes } });

  buildPanel(panel, options);
  panel.querySelector("#name").value = settings.name;
  change({});

  panel.addEventListener("input", ({ target }) => {
    if (target.name === "gear") change({ gear: toggle(settings.gear, target.value) });
    else if (target.name === "defence") change({ defences: toggle(settings.defences, target.value) });
    else if (target.name === "hide") change({ hide: target.value });
    else if (target.name === "text") changeTheme({ text: { ...settings.theme.text, [target.id.replace("text-", "")]: target.value } });
    else if (target.id === "accent") changeTheme({ accent: target.value });
    else if (target.id === "name") change({ name: target.value.trim() });
  });
  panel.addEventListener("click", ({ target }) => {
    if (target.matches(".swatch")) changeTheme({ accent: target.value });
    else if (target.id === "resetText") changeTheme({ text: {} });
  });
  panel.addEventListener("submit", (event) => {
    event.preventDefault();
    try {
      const file = ask("download", settings);
      save(file);
      result.textContent = `Move ${file.name} to Documents\\My Games\\Path of Exile 2 (inside OneDrive, if that holds your Documents). In the game, open Options, Game, Item Filter, press reload and choose it.`;
    } catch (error) {
      result.textContent = `Nothing downloaded: ${error.message}.`;
    }
  });
  ground.addEventListener("change", ({ target }) => {
    if (target.name === "ground") ground.classList.toggle("sand", target.value === "sand");
    else draw();
  });
}

try {
  start(await loadEngine());
} catch (error) {
  drops.replaceChildren(`The filter maker could not start: ${error.message}. Reload the page, or try a newer browser.`);
}
