// Keeps the settings, and connects the controls to the engine and the drawing.
import { showCheck } from "./check.js";
import { buildEditor, readControl, showLook } from "./editor.js";
import { loadEngine } from "./engine.js";
import { element } from "./dom.js";
import { buildGrid, showGrid } from "./grid.js";
import { drawDrops } from "./ground.js";
import { buildItems, showFound, showItem } from "./items.js";
import { buildPanel, showKinds, showLevel, showSettings, showWarnings } from "./panel.js";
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
const area = find("#area");

// What the side shows: the build, one look, the single items, or a drop to check.
const BUILD = { view: "build" };
// The kind and rarity are there if they decide whether these drops show.
const onLook = (look, kind = "", rarity = "") => ({ view: "look", look, kind, rarity });
const onDrop = ({ dataset: { look, kind, rarity } }) => onLook(look, kind, rarity);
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
  let level = store.loadLevel();
  let openKind = ""; // whose levels and looks the grid shows
  const areaLevel = () => Number(area.querySelector("input").value);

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
    if (side.view === "look") showLook(editor, preview.looks[side.look], { item: ownItem(), playable: sounds.playable, show: showing(), level });
    if (side.view === "items") showItem(items, side.item, preview);
    if (side.view === "check") checkDrop();
  }

  /** What the checkbox of the editor is about, or nothing if the looks are shared by several choices. */
  function showing() {
    const { kind, rarity, look, shared } = side;
    if (shared) return undefined;
    if (kind) return { label: `Show ${preview.kinds[kind].names[rarity]}`, checked: preview.kinds[kind].show[rarity] };
    return { label: "Show these drops", checked: preview.looks[look].values.show };
  }

  function setLevel(next) {
    level = next;
    store.saveLevel(level);
    update();
    panel.scrollTop = 0;
  }

  /** Shows or hides rarities of kinds of item. No rarities means what the switches in Basic are about. */
  function choose(kinds, rarities, show) {
    change(ask("choose", { settings, kinds, rarities, show }));
  }

  function changeKind(kind, changes) {
    const kinds = { ...settings.kinds, [kind]: { ...settings.kinds[kind], ...changes } };
    change(ask("restore", { ...settings, kinds })); // which also leaves out what no longer says anything
  }

  function checkDrop() {
    const text = check.elements.text.value;
    if (!text.trim()) return showCheck(check, {});
    try {
      showCheck(check, { checked: ask("check", { settings, text, areaLevel: areaLevel() }) });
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
    preview = ask("preview", { settings, areaLevel: areaLevel() });
    // The page wears the player's accent too.
    document.documentElement.style.setProperty("--accent", settings.theme.accent);
    showSettings(panel, options, settings);
    showWarnings(panel, preview.warnings);
    showLevel(panel, level, preview.beyond);
    showKinds(panel, preview.kinds);
    showGrid(grid, settings.kinds, preview.kinds, { expert: level === "expert", open: openKind });
    area.hidden = level !== "expert" && !preview.usesLevels;
    area.querySelector("output").value = areaLevel();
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

  const grid = find("#grid");
  buildPanel(panel, options);
  buildGrid(grid, options);
  Object.assign(area.querySelector("input"), { min: options.levels.min, max: options.levels.max, value: 65 });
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
    else if (target.name === "kind") choose([target.value], [], target.checked);
    else if (target.name === "level") setLevel(target.value);
    else if (target.name === "outgrown") changeKind(target.dataset.kind, { outgrown: target.checked });
    else if (target.name === "text") changeTheme({ text: { ...settings.theme.text, [target.id.replace("text-", "")]: target.value } });
    else if (target.id === "accent") changeTheme({ accent: target.value });
  });
  // When the player is done typing: a 6 on the way to 65 is not a choice.
  panel.addEventListener("change", ({ target }) => {
    if (target.type !== "number") return;
    const { min, max } = options.levels;
    const wanted = Math.round(Number(target.value));
    changeKind(target.dataset.kind, { [target.name]: target.value.trim() && wanted ? Math.min(max, Math.max(min, wanted)) : 0 });
  });
  grid.addEventListener("click", ({ target }) => {
    const { kind, rarity } = target.dataset;
    if (target.matches(".cell")) choose([kind], [rarity], !preview.kinds[kind].show[rarity]);
    else if (target.matches(".head")) {
      const some = options.kinds.filter(({ rarities }) => rarities.includes(rarity)).map(({ id }) => id);
      choose(some, [rarity], !some.every((id) => preview.kinds[id].show[rarity]));
    } else if (target.matches(".type")) {
      openKind = openKind === kind ? "" : kind;
      update();
    } else if (target.matches(".look")) open(onLook(target.value, kind, rarity));
  });
  panel.addEventListener("click", ({ target }) => {
    if (target.closest("#carried") && target.value) setLevel(target.value);
    else if (target.matches(".swatch")) changeTheme({ accent: target.value });
    else if (target.id === "resetText") changeTheme({ text: {} });
  });

  editor.addEventListener("input", ({ target }) => {
    if (target.name === "show" && side.kind) choose([side.kind], [side.rarity], target.checked);
    else changeLook({ [target.name]: readControl(target) });
  });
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
    else if (target.id === "sharedLook") open({ ...onLook(target.value), shared: true });
    else if (target.name === "advanced") setLevel("advanced");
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
    if (drop) open(onDrop(drop));
    else if (target.name === "look") open(onDrop(check.querySelector(".drop")));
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
    if (drop) open(onDrop(drop));
  });
  area.addEventListener("input", update);
  ground.addEventListener("change", ({ target }) => {
    if (target.name === "area") return;
    if (target.name === "ground") ground.classList.toggle("sand", target.value === "sand");
    else draw();
  });
}

try {
  await start(await loadEngine());
} catch (error) {
  drops.replaceChildren(`The filter maker could not start: ${error.message}. Reload the page, or try a newer browser.`);
}
