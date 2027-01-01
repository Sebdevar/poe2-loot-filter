// The grid that says which rarities of each kind of item show, and the levels and looks of one kind.
import { element } from "./dom.js";

function levelRow(kind, name, label, { min, max }) {
  const field = element("input", { type: "number", name, min, max, placeholder: "any" });
  field.dataset.kind = kind;
  return element("label", { className: "level" }, label, field);
}

function more({ id, outgrows }, levels) {
  const box = element("input", { type: "checkbox", name: "outgrown" });
  box.dataset.kind = id;
  const parts = element("div", { className: "more", hidden: true },
    levelRow(id, "from", "Only from area level", levels),
    levelRow(id, "to", "Only up to area level", levels),
    levelRow(id, "itemLevel", "Lowest item level", levels),
    outgrows ? element("label", { className: "check" }, box, "Hide flasks you have outgrown") : "",
    outgrows ? element("p", { className: "note" }, "A flask is outgrown 10 levels after a better one starts to drop.") : "",
    element("div", { className: "warnings", role: "status" }),
    element("p", { className: "looks" }, "Change how they look and sound:"));
  parts.dataset.more = id;
  return parts;
}

/** Fills the grid. Its buttons carry the kind and rarity they are about. */
export function buildGrid(grid, { kinds, rarities, levels }) {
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
        ? Object.assign(button("cell", "", { kind: kind.id, rarity: id }), { ariaLabel: `${label} ${kind.label.toLowerCase()}` })
        : element("span", { className: "none", title: "These do not exist" }, "-"));
    }
    grid.append(more(kind, levels));
  }
}

/** Makes the grid show the choices. Only an expert can open a kind. */
export function showGrid(grid, rules, kinds, { expert, open }) {
  for (const cell of grid.querySelectorAll(".cell")) {
    const shown = kinds[cell.dataset.kind].show[cell.dataset.rarity];
    cell.ariaPressed = String(shown);
    cell.textContent = shown ? "Show" : "Hide";
  }
  for (const type of grid.querySelectorAll(".type")) {
    const { kind } = type.dataset;
    type.disabled = !expert;
    type.ariaExpanded = expert ? String(open === kind) : null;
    const rule = rules[kind] ?? {};
    type.classList.toggle("limited", Boolean(rule.from || rule.to || rule.itemLevel || rule.outgrown));
  }
  for (const part of grid.querySelectorAll(".more")) {
    const kind = part.dataset.more;
    part.hidden = !expert || open !== kind;
    if (part.hidden) continue;
    const { looks, warning } = kinds[kind];
    const rule = rules[kind] ?? {};
    for (const field of part.querySelectorAll("[type=number]")) field.value = rule[field.name] || "";
    const outgrown = part.querySelector("[name=outgrown]");
    if (outgrown) outgrown.checked = Boolean(rule.outgrown);
    part.querySelector(".warnings").replaceChildren(...(warning ? [element("p", {}, warning)] : []));
    const list = part.querySelector(".looks");
    list.hidden = !looks?.length;
    for (const look of list.querySelectorAll(".look")) look.remove();
    list.append(...(looks ?? []).map(({ id, title, rarity }) => {
      const made = element("button", { type: "button", className: "link look", value: id }, title);
      Object.assign(made.dataset, { kind, rarity });
      return made;
    }));
  }
}
