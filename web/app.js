// Connects the controls to the engine, the player's filter and the drawing.
import { buildCheck, showCheck } from "./check.js";
import { canFocus, isTextField } from "./dom.js";
import { buildEditor, showLook } from "./editor.js";
import { createEdits, itemLook, itemOfLook } from "./edits.js";
import { loadEngine } from "./engine.js";
import { readFilter, receiveFiles, saveFile } from "./files.js";
import { buildFinish, offerLink, showFinish, tell } from "./finish.js";
import { buildGrid, focusKind, showGrid } from "./grid.js";
import { drawDrops } from "./ground.js";
import { buildItems, showItem } from "./items.js";
import { makeLink } from "./link.js";
import { buildNotice, showNotice } from "./notice.js";
import { buildPanel, showChanged, showColorWarnings, showImproved, showKinds, showLevel, showSaved, showSettings } from "./panel.js";
import { firstFilter, startSession } from "./session.js";
import { BUILD, CHECK, createSide, onDrop, onItem, onLook } from "./side.js";
import { loadSounds } from "./sound.js";
import * as store from "./store.js";
import { buildUndo, showUndo } from "./undo.js";

const find = (selector) => document.querySelector(selector);
const ground = find("#ground");
const drops = find("#drops");
const panel = find("#panel");
const grid = find("#grid");
const editor = find("#editor");
const items = find("#items");
const check = find("#check");
const finish = find("#finish");
const notice = find("#kept");
const bar = find("#bar");

async function start(ask) {
  const options = ask("options");
  const sounds = await loadSounds();
  const first = await firstFilter(ask, options.start);
  const session = startSession(first, options.start, update);
  const edits = createEdits(session, ask);
  const findDrop = (look) => look && drops.querySelector(`[data-look="${CSS.escape(look)}"]`);
  const side = createSide({ build: panel, look: editor, items, check }, draw, findDrop);
  let preview;
  let level = store.loadLevel();
  let areaLevel = store.loadAreaLevel(); // of the drop that the player checks
  let openKind = ""; // whose levels and looks the grid shows

  // --- Showing ---

  function update() {
    const { settings } = session;
    const used = document.activeElement;
    preview = ask("preview", settings);
    // The page wears the player's accent too.
    document.documentElement.style.setProperty("--accent", settings.theme.accent);
    showSettings(panel, options, settings);
    showColorWarnings(panel, preview.warnings);
    showLevel(panel, level, preview);
    showKinds(panel, preview.kinds);
    showImproved(panel, preview.improved);
    showChanged(panel, preview.changed);
    showGrid(grid, settings, preview.kinds, { expert: level === "expert", open: openKind });
    showFinish(finish, { name: settings.name, summary: preview.problem || preview.summary });
    showSaved(panel, session.saved);
    showNotice(notice, session.kept);
    showUndo(bar, session);
    leaveLostLook();
    draw();
    // The change may have taken away the control that had the keyboard.
    if (used !== document.body && !canFocus(document.activeElement)) side.focus();
  }

  /** An undo can take away the look of a single item that is being edited. */
  function leaveLostLook() {
    const { view, look } = side.current;
    if (view !== "look" || preview.looks[look]) return;
    const name = itemOfLook(look);
    side.show(name ? onItem(name) : BUILD);
  }

  function draw() {
    const { view, look, kind, rarity, item } = side.current;
    drawDrops(drops, preview.drops, {
      loose: find("[name=view]:checked").value === "loose", showHidden: find("#hidden").checked,
      selected: look, hint: preview.missing,
    });
    if (view === "look") {
      showLook(editor, preview.looks[look], { item: lookItem(), kind: canLevel(rarity) ? labelOf(kind) : "", playable: sounds.playable, show: showing(), level });
    }
    if (view === "items") showItem(items, item, preview, options.usual);
    if (view === "check") checkDrop();
  }

  // The item that the player clicked, or whose own look is being edited, if any.
  const lookItem = () => side.current.item || itemOfLook(side.current.look);
  const canLevel = (wanted) => options.rarities.some(({ id, levels }) => id === wanted && levels);
  const labelOf = (kind) => options.kinds.find(({ id }) => id === kind)?.label ?? "";

  /** What the checkbox of the editor is about, or nothing if the looks are shared by several choices. */
  function showing() {
    const { kind, rarity, look, shared } = side.current;
    if (shared) return undefined;
    if (kind) return { label: `Show ${preview.kinds[kind].names[rarity]}`, checked: preview.kinds[kind].show[rarity] };
    return { label: "Show these drops", checked: preview.looks[look].values.show };
  }

  function checkDrop() {
    const text = check.elements.text.value;
    const { usesLevels } = preview;
    if (!text.trim()) return showCheck(check, { usesLevels });
    try {
      showCheck(check, { checked: ask("check", { settings: session.settings, text, areaLevel }), usesLevels });
    } catch (error) {
      showCheck(check, { problem: error.message, usesLevels });
    }
  }

  function setLevel(next) {
    level = next;
    store.saveLevel(level);
    update();
    panel.scrollTop = 0;
  }

  // --- Other filters ---

  /** Shows another filter in place of the current one. */
  function replace(reason, settings) {
    side.show(BUILD);
    session.replace(reason, settings);
  }

  async function openFile(file) {
    try {
      const { settings, edited } = ask("reopen", await readFilter(file));
      replace("file", settings);
      tell(finish, edited
        ? `Opened ${file.name}. Someone changed it by hand: those changes are not shown here, and a new download will not have them.`
        : `Opened ${file.name}. Change what you like, then download it again to replace the old file.`);
    } catch (error) {
      tell(finish, `${file.name} could not be opened: ${error.message}.`);
    }
  }

  // --- Connecting the controls ---

  const openItem = (name) => side.open(onItem(name));
  function openLook(look, ...about) {
    side.open(onLook(look, ...about));
    findDrop(look)?.scrollIntoView({ block: "nearest" }); // the player did not come from the drop
  }

  buildPanel(panel, options, {
    ...edits,
    showKind: (kind, show) => edits.choose([kind], [], show),
    setLevel,
    openLook,
    openItem,
  });
  buildGrid(grid, options, {
    toggle: (kind, rarity) => edits.choose([kind], [rarity], !preview.kinds[kind].show[rarity]),
    toggleColumn(rarity) {
      const some = options.kinds.filter(({ rarities }) => rarities.includes(rarity)).map(({ id }) => id);
      edits.choose(some, [rarity], !some.some((id) => preview.kinds[id].show[rarity])); // most come to hide them
    },
    toggleKind(kind) {
      openKind = openKind === kind ? "" : kind;
      update();
    },
    setRule: edits.changeKind,
    setMagicLevel: edits.setMagicLevel,
    openLook,
  });
  buildEditor(editor, options.editor, sounds.playable, {
    show(show) {
      const { kind, rarity, look } = side.current;
      if (kind) edits.choose([kind], [rarity], show);
      else edits.changeLook(look, { show });
    },
    change: (changes, gesture) => edits.changeLook(side.current.look, changes, gesture),
    listen() {
      const { sound, volume } = preview.looks[side.current.look].values;
      sounds.play(sound, volume);
    },
    reset: () => edits.resetLook(side.current.look),
    seeMore: () => setLevel("advanced"),
    openItem,
    treatItem: () => openItem(lookItem()),
    openShared: (look) => side.open({ ...onLook(look), shared: true }),
    openLevels() {
      openKind = side.current.kind;
      side.show(BUILD);
      setLevel("expert");
      focusKind(grid, openKind);
    },
  });
  buildItems(items, options.treatments, {
    search: (text) => ask("search", text),
    treat(treatment) {
      const { item } = side.current;
      edits.treat(item, treatment);
      if (treatment === "own") openLook(itemLook(item));
    },
    reset: () => edits.treat(side.current.item),
    openItem,
    openLook: () => openLook(itemLook(side.current.item)),
  });
  buildCheck(check, options.levels, areaLevel, {
    check(newLevel) {
      if (newLevel) store.saveAreaLevel(areaLevel = newLevel);
      checkDrop();
    },
    openDrop: (drop) => side.open(onDrop(drop)),
    openItem,
  });
  buildFinish(finish, {
    rename: edits.rename,
    download() {
      try {
        const file = ask("download", session.settings);
        saveFile(file);
        tell(finish, `Downloaded ${file.name}. Move it to the game's folder, then press reload in the game. “How to use it in the game” shows where.`);
      } catch (error) {
        tell(finish, `Nothing downloaded: ${error.message}.`);
      }
    },
    async copyLink() {
      const link = await makeLink(session.settings);
      try {
        await navigator.clipboard.writeText(link);
        tell(finish, "Link copied. It contains all your settings.");
      } catch {
        offerLink(finish, link);
      }
    },
  });
  buildNotice(notice, {
    takeBack() {
      try {
        const settings = ask("restore", session.kept.settings);
        side.show(BUILD);
        session.takeBack(settings);
      } catch (error) {
        tell(finish, `Your earlier filter could not be opened: ${error.message}.`);
      }
    },
    forget: session.forgetKept,
  });
  buildUndo(bar, session);
  receiveFiles(find("#openFile"), find("#filterFile"), openFile);

  find("#startOver").addEventListener("click", () => replace("reset", options.start));
  find("#skip").addEventListener("click", side.focus);
  find("#openItems").addEventListener("click", () => {
    openItem();
    items.elements.search.focus();
  });
  function openCheck() {
    side.open(CHECK);
    check.elements.text.focus();
  }
  find("#openCheck").addEventListener("click", openCheck);
  // An item copied from the game can be pasted anywhere, except where the player is typing something else.
  // While the check is open, any other text is meant for it too, and gets an answer.
  document.addEventListener("paste", (event) => {
    const text = event.clipboardData.getData("text");
    const forCheck = /^Rarity: /m.test(text) || (side.current.view === "check" && text.trim() && !isTextField(event.target));
    if (event.target === check.elements.text || !forCheck) return;
    event.preventDefault();
    check.elements.text.value = text;
    side.open(CHECK);
  });

  ground.addEventListener("click", ({ target }) => {
    const drop = target.closest(".drop");
    if (drop) side.open(onDrop(drop));
  });
  ground.addEventListener("change", ({ target }) => {
    if (target.name === "ground") ground.classList.toggle("sand", target.value === "sand");
    else draw();
  });
  for (const back of document.querySelectorAll(".back")) back.addEventListener("click", () => side.open(BUILD));
  document.addEventListener("submit", (event) => event.preventDefault()); // the page answers every form itself
  // The player let go of a slider or left a control. Arrow keys on a slider are one change until then.
  for (const end of ["pointerup", "focusout"]) document.addEventListener(end, session.settle);
  document.addEventListener("change", ({ target }) => {
    if (target.type === "color") session.settle(); // closed the colour picker, which keeps the keyboard
  });
  // A link pasted into this tab changes only the part after the #, which does not load the page again.
  addEventListener("hashchange", () => location.reload());

  find("#side").hidden = find("#skip").hidden = false;
  update();
  tell(finish, first.problem);
}

try {
  await start(await loadEngine());
} catch (error) {
  drops.replaceChildren(`The filter maker could not start: ${error.message}. Reload the page, or try a newer browser.`);
}
