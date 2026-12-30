// Keeps the settings, and connects the controls to the engine and the drawing.
import { showCheck } from "./check.js";
import { buildEditor, readControl, showLook } from "./editor.js";
import { loadEngine } from "./engine.js";
import { element } from "./dom.js";
import { drawDrops } from "./ground.js";
import { buildItems, showFound, showItem } from "./items.js";
import { buildPanel, showSettings, showWarnings } from "./panel.js";
import { loadSounds } from "./sound.js";
import * as store from "./store.js";

const find = (selector) => document.querySelector(selector);
const ground = find("#ground");
const drops = find("#drops");
const panel = find("#panel");
const editor = find("#editor");
const items = find("#items");
const check = find("#check");
const finish = find("#finish");
const result = find("#result");
const notice = find("#kept");

// What the side shows: the build, one look, the single items, or a drop to check.
const BUILD = { view: "build" };
const onLook = (look) => ({ view: "look", look });
const onItem = (item) => ({ view: "items", item });
const CHECK = { view: "check" };
// The engine names the look of a single item like this.
const itemLook = (name) => `item:${name}`;

const KEPT_MESSAGES = {
  link: "This filter came from a link. Your own is safe.",
  reset: "You started over. Your last filter is safe.",
  file: "You opened a filter. The one you had before is safe.",
};

const LARGEST_FILTER = 5_000_000; // bytes; finished filters are far smaller

function toggle(list, value) {
  return list.includes(value) ? list.filter((other) => other !== value) : [...list, value];
}

function without(object, key) {
  const { [key]: _, ...rest } = object;
  return rest;
}

function save({ name, text }) {
  const url = URL.createObjectURL(new Blob([text], { type: "application/octet-stream" }));
  Object.assign(document.createElement("a"), { href: url, download: name }).click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

/** Settings to begin with: from a link, from the last visit, or the defaults. */
async function firstSettings(ask, defaults) {
  let mine = null;
  let problem = "";
  try {
    const saved = store.loadSettings();
    if (saved) mine = ask("restore", saved);
  } catch (error) {
    problem = `Your saved filter could not be opened: ${error.message}.`;
  }
  try {
    const linked = await store.takeLink();
    if (linked) {
      const shared = ask("restore", linked);
      store.keepBefore("link", mine, shared, defaults);
      store.saveSettings(shared);
      return { settings: shared, problem };
    }
  } catch (error) {
    problem = `The link could not be opened: ${error.message}.`;
  }
  return { settings: mine ?? defaults, problem };
}

async function start(ask) {
  const options = ask("options");
  const sounds = await loadSounds();
  let { settings, problem } = await firstSettings(ask, options.start);
  let preview;
  let side = BUILD;

  // The item whose own look is being edited, if any.
  const ownItem = () => preview.changed.find((name) => itemLook(name) === side.look);

  function draw() {
    drawDrops(drops, preview.drops, {
      loose: find("[name=view]:checked").value === "loose", showHidden: find("#hidden").checked,
      selected: side.look, hint: preview.missing,
    });
    panel.hidden = side.view !== "build";
    editor.hidden = side.view !== "look";
    items.hidden = side.view !== "items";
    check.hidden = side.view !== "check";
    if (side.view === "look") showLook(editor, preview.looks[side.look], ownItem(), sounds.playable);
    if (side.view === "items") showItem(items, side.item, preview);
    if (side.view === "check") checkDrop();
  }

  function checkDrop() {
    const text = check.elements.text.value;
    if (!text.trim()) return showCheck(check, {});
    try {
      showCheck(check, { checked: ask("check", { settings, text }) });
    } catch (error) {
      showCheck(check, { problem: error.message });
    }
  }

  function showNotice() {
    const message = KEPT_MESSAGES[store.loadKept()?.reason];
    notice.hidden = !message;
    notice.querySelector("span").textContent = message ?? "";
  }

  function change(changes) {
    settings = { ...settings, ...changes };
    store.saveSettings(settings);
    update();
  }

  /** Shows other settings in place of the current ones. */
  function replace(others) {
    settings = others;
    store.saveSettings(settings);
    finish.elements.name.value = settings.name;
    side = BUILD;
    update();
    showNotice();
  }

  function update() {
    preview = ask("preview", settings);
    // The page wears the player's accent too.
    document.documentElement.style.setProperty("--accent", settings.theme.accent);
    showSettings(panel, options, settings);
    showWarnings(panel, preview.warnings);
    find("#summary").textContent = preview.missing || preview.summary;
    result.textContent = "";
    draw();
  }
  const changeTheme = (changes) => change({ theme: { ...settings.theme, ...changes } });

  function changeLook(changes) {
    const { changes: all } = settings;
    change({ changes: { ...all, [side.look]: { ...all[side.look], ...changes } } });
  }

  function open(next) {
    const previous = side;
    side = next;
    draw();
    const shown = { build: panel, look: editor, items, check }[side.view];
    shown.scrollTop = 0;
    if (side.view !== "build") shown.querySelector("h2").focus();
    else if (previous.look) drops.querySelector(`[data-look="${CSS.escape(previous.look)}"]`)?.focus();
  }

  function treat(name, treatment) {
    const look = itemLook(name);
    // A new treatment starts fresh, without changes made to the item's earlier look.
    change({ items: { ...settings.items, [name]: treatment }, changes: without(settings.changes, look) });
    if (treatment === "own") open(onLook(look));
  }

  buildPanel(panel, options);
  buildEditor(editor, options.editor, sounds.playable);
  buildItems(items, options.treatments);
  finish.elements.name.value = settings.name;
  find("#side").hidden = false;
  update();
  showNotice();
  result.textContent = problem;

  panel.addEventListener("input", ({ target }) => {
    if (target.name === "gear") change({ gear: toggle(settings.gear, target.value) });
    else if (target.name === "defence") change({ defences: toggle(settings.defences, target.value) });
    else if (target.name === "hide") change({ hide: target.value });
    else if (target.name === "text") changeTheme({ text: { ...settings.theme.text, [target.id.replace("text-", "")]: target.value } });
    else if (target.id === "accent") changeTheme({ accent: target.value });
  });
  panel.addEventListener("click", ({ target }) => {
    if (target.matches(".swatch")) changeTheme({ accent: target.value });
    else if (target.id === "resetText") changeTheme({ text: {} });
  });

  editor.addEventListener("input", ({ target }) => changeLook({ [target.name]: readControl(target) }));
  const listen = () => {
    const { sound, volume } = preview.looks[side.look].values;
    sounds.play(sound, volume);
  };
  // When the player lets go of the slider, not at every step.
  editor.addEventListener("change", ({ target }) => {
    if (target.name === "sound" || target.name === "volume") listen();
  });
  editor.addEventListener("click", ({ target }) => {
    if (target.name === "listen") listen();
    else if (target.matches(".item-chip")) open(onItem(target.value));
    else if (target.id === "treat") open(onItem(ownItem()));
    else if (target.name === "reset") change({ changes: without(settings.changes, side.look) });
  });

  items.addEventListener("input", ({ target }) => {
    if (target.name === "search") showFound(items, ask("search", target.value));
    else if (target.name === "treatment") treat(side.item, target.value);
  });
  items.addEventListener("click", ({ target }) => {
    const chosen = target.closest(".found button, .item-chip");
    if (chosen) open(onItem(chosen.value));
    else if (target.id === "ownLook") open(onLook(itemLook(side.item)));
  });
  check.addEventListener("input", checkDrop);
  check.addEventListener("click", ({ target }) => {
    const drop = target.closest(".drop");
    if (drop) open(onLook(drop.dataset.look));
    else if (target.name === "look") open(onLook(target.value));
    else if (target.name === "treat") open(onItem(target.value));
  });
  find("#openCheck").addEventListener("click", () => {
    open(CHECK);
    check.elements.text.focus();
  });
  // An item copied from the game can be pasted anywhere, except where the player is typing something else.
  document.addEventListener("paste", (event) => {
    const text = event.clipboardData.getData("text");
    if (event.target === check.elements.text || !/^Rarity: /m.test(text)) return;
    event.preventDefault();
    check.elements.text.value = text;
    open(CHECK);
  });

  find("#openItems").addEventListener("click", () => {
    open(onItem());
    items.elements.search.focus();
  });
  for (const back of document.querySelectorAll(".back")) back.addEventListener("click", () => open(BUILD));
  for (const form of [panel, editor, items, check]) form.addEventListener("submit", (event) => event.preventDefault());

  finish.addEventListener("input", ({ target }) => change({ name: target.value.trim() }));
  finish.addEventListener("submit", (event) => {
    event.preventDefault();
    try {
      const file = ask("download", settings);
      save(file);
      result.textContent = `Move ${file.name} to Documents\\My Games\\Path of Exile 2 (inside OneDrive, if that holds your Documents). In the game, open Options, Game, Item Filter, press reload and choose it.`;
    } catch (error) {
      result.textContent = `Nothing downloaded: ${error.message}.`;
    }
  });

  find("#copyLink").addEventListener("click", async () => {
    const link = await store.makeLink(settings);
    try {
      await navigator.clipboard.writeText(link);
      result.textContent = "Link copied. It contains all your settings.";
    } catch {
      const field = element("input", { className: "shared-link", value: link, readOnly: true, ariaLabel: "Link to this filter" });
      result.replaceChildren("Copy this link. It contains all your settings.", field);
      field.select();
    }
  });
  async function openFile(file) {
    if (!file) return;
    try {
      if (file.size > LARGEST_FILTER) throw new Error("it is too large to be a filter");
      const { settings: opened, edited } = ask("reopen", await file.text());
      store.keepBefore("file", settings, opened, options.start);
      replace(opened);
      result.textContent = edited
        ? `Opened ${file.name}. Someone changed it by hand: those changes are not shown here, and a new download will not have them.`
        : `Opened ${file.name}. Change what you like, then download it again to replace the old file.`;
    } catch (error) {
      result.textContent = `${file.name} could not be opened: ${error.message}.`;
    }
  }
  const picker = find("#filterFile");
  find("#openFile").addEventListener("click", () => picker.click());
  picker.addEventListener("change", async () => {
    await openFile(picker.files[0]);
    picker.value = ""; // so the same file can be chosen again
  });
  // A file can also be dropped anywhere on the page.
  const hasFile = (event) => event.dataTransfer?.types.includes("Files");
  document.addEventListener("dragover", (event) => {
    if (hasFile(event)) event.preventDefault();
  });
  document.addEventListener("drop", (event) => {
    if (!hasFile(event)) return;
    event.preventDefault();
    openFile(event.dataTransfer.files[0]);
  });

  find("#startOver").addEventListener("click", () => {
    store.keepBefore("reset", settings, options.start, options.start);
    replace(options.start);
  });
  find("#restoreKept").addEventListener("click", () => {
    replace(ask("restore", store.loadKept().settings));
    store.forgetKept();
    showNotice();
  });
  find("#forgetKept").addEventListener("click", () => {
    store.forgetKept();
    showNotice();
  });
  // A link pasted into this tab changes only the part after the #, which does not load the page again.
  addEventListener("hashchange", () => location.reload());

  ground.addEventListener("click", ({ target }) => {
    const drop = target.closest(".drop");
    if (drop) open(onLook(drop.dataset.look));
  });
  ground.addEventListener("change", ({ target }) => {
    if (target.name === "ground") ground.classList.toggle("sand", target.value === "sand");
    else draw();
  });
}

try {
  await start(await loadEngine());
} catch (error) {
  drops.replaceChildren(`The filter maker could not start: ${error.message}. Reload the page, or try a newer browser.`);
}
