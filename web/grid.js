// The grid that says which rarities of each kind of item show, and the levels and looks of one kind.
import { element, readNumber, showButtons, showWarnings } from "./dom.js";

function levelRow(kind, name, label, { min, max }) {
  const field = element("input", { type: "number", name, min, max, placeholder: "any" });
  field.dataset.kind = kind;
  return element("label", { className: "level" }, label, field);
}

/** A lowest item level for the magic items of each class. */
function magicRows(kind, classes, levels) {
  return element("div", { className: "magic" },
    element("p", {}, "Lowest item level for magic ones only:"),
    ...classes.map((name) => {
      const row = levelRow(kind, "magic", name, levels);
      row.querySelector("input").dataset.class = name;
      return row;
    }),
    element("p", { className: "note" }, "Below that level, the note under the types says what happens to ones with sockets or quality."));
}

function more({ id, outgrows, perClass }, { levels, weapons, offHands }) {
  const box = element("input", { type: "checkbox", name: "outgrown" });
  box.dataset.kind = id;
  const parts = element("div", { className: "more", hidden: true },
    element("p", { className: "note" }, "Area level is the level of the place you are in. Item level is written on the item. Levels never hide uniques."),
    levelRow(id, "from", "Only from area level", levels),
    levelRow(id, "to", "Only up to area level", levels),
    levelRow(id, "itemLevel", "Lowest item level", levels),
    perClass ? magicRows(id, [...weapons, ...offHands], levels) : "",
    outgrows ? element("label", { className: "check" }, box, "Hide life and mana flasks you have outgrown") : "",
    outgrows ? element("p", { className: "note" }, "A flask is outgrown 10 levels after a better one starts to drop.") : "",
    element("div", { className: "warnings", role: "status" }),
    element("p", { className: "looks" }, "Change how they look and sound:"));
  parts.dataset.more = id;
  return parts;
}

/**
 * Fills the grid. Its buttons carry the kind and rarity they are about.
 * Actions: toggle, toggleColumn, toggleKind, setRule, showOutgrown, setMagicLevel, openLook.
 */
export function buildGrid(grid, options, actions) {
  const { kinds, rarities } = options;
  const button = (className, text, data) => {
    const made = element("button", { type: "button", className }, text);
    Object.assign(made.dataset, data);
    return made;
  };
  grid.append(element("span"), ...rarities.map(({ id, label }) =>
    Object.assign(button("head", label, { rarity: id }), { title: `Show or hide ${label.toLowerCase()} for every type` })));
  let group = "";
  for (const kind of kinds) {
    if (kind.group !== group) grid.append(element("h3", {}, group = kind.group));
    grid.append(button("type", kind.label, { kind: kind.id }));
    for (const { id, label } of rarities) {
      grid.append(kind.rarities.includes(id)
        ? Object.assign(button("cell", "", { kind: kind.id, rarity: id }), { value: `${label} ${kind.label.toLowerCase()}` })
        : element("span", { className: "none", title: "These do not exist" }, "-"));
    }
    grid.append(more(kind, options));
  }
  grid.addEventListener("click", ({ target }) => {
    const { kind, rarity } = target.dataset;
    if (target.matches(".cell")) actions.toggle(kind, rarity);
    else if (target.matches(".head")) actions.toggleColumn(rarity);
    else if (target.matches(".type")) actions.toggleKind(kind);
    else if (target.matches(".look")) actions.openLook(target.value, kind, rarity);
  });
  // When the player is done typing: a 6 on the way to 65 is not a choice.
  grid.addEventListener("change", ({ target }) => {
    const { kind, class: one } = target.dataset;
    if (target.name === "outgrown") actions.showOutgrown(!target.checked);
    else if (one) actions.setMagicLevel(kind, one, readNumber(target));
    else actions.setRule(kind, { [target.name]: readNumber(target) });
  });
}

/** Brings one kind into view, for the player who came to set its levels. */
export function focusKind(grid, kind) {
  const type = grid.querySelector(`.type[data-kind="${CSS.escape(kind)}"]`);
  type.scrollIntoView();
  type.focus();
}

/** One choice for all flasks. Older filters can have it for only some of them. */
function showOutgrown(grid, rules) {
  const boxes = [...grid.querySelectorAll("[name=outgrown]")];
  const hides = boxes.map(({ dataset }) => Boolean(rules[dataset.kind]?.outgrown));
  for (const box of boxes) {
    box.checked = hides.every(Boolean);
    box.indeterminate = !box.checked && hides.some(Boolean);
  }
}

/** Makes the grid show the choices. Only an expert can open a kind. */
export function showGrid(grid, { gear, kinds: rules }, kinds, { expert, open }) {
  for (const cell of grid.querySelectorAll(".cell")) {
    const shown = kinds[cell.dataset.kind].show[cell.dataset.rarity];
    cell.classList.toggle("shown", shown);
    cell.textContent = shown ? "Show" : "Hide";
    cell.ariaLabel = `${cell.value}: ${cell.textContent}`;
  }
  for (const type of grid.querySelectorAll(".type")) {
    const { kind } = type.dataset;
    type.disabled = !expert;
    type.ariaExpanded = expert ? String(open === kind) : null;
    type.classList.toggle("limited", kinds[kind].byLevel);
  }
  showOutgrown(grid, rules);
  for (const part of grid.querySelectorAll(".more")) {
    const kind = part.dataset.more;
    part.hidden = !expert || open !== kind;
    if (part.hidden) continue;
    const { looks, warning } = kinds[kind];
    const rule = rules[kind] ?? {};
    for (const field of part.querySelectorAll("[type=number]")) {
      const { class: one } = field.dataset;
      field.value = (one ? rule.magic?.[one] : rule[field.name]) || "";
      if (one) field.parentElement.hidden = !gear.includes(one);
    }
    const magic = part.querySelector(".magic");
    if (magic) magic.hidden = !gear.length || !kinds[kind].show.Magic;
    showWarnings(part.querySelector(".warnings"), warning ? [warning] : []);
    const list = part.querySelector(".looks");
    list.hidden = !looks?.length;
    showButtons(list, (looks ?? []).map(({ id, title, rarity }) => {
      const made = element("button", { type: "button", className: "link look", value: id }, title);
      Object.assign(made.dataset, { kind, rarity });
      return made;
    }));
  }
}
