// Draws the drops on the ground.
import { element } from "./dom.js";

// Beams have the game's own colours. These are close to what the game shows.
const BEAMS = {
  Red: "#e0302c", Orange: "#e8832c", Yellow: "#e6cf3c", Green: "#36c24a", Cyan: "#3cc8c8",
  Blue: "#3c78f0", Purple: "#a04af0", Pink: "#f060b0", Brown: "#b06a38", White: "#f0f0f0",
};
// The game draws labels a little smaller than the size in a filter suggests.
const SCALE = 0.78;
const PILE_OFFSETS = [[0, 0], [9, 9], [-7, -7], [4, 11], [-10, -4], [6, 5]];

/** Draws one label. */
export function label({ look: id, kind, rarity, item, name, caption, hidden, label: look }, selected) {
  const drop = element("button", {
    type: "button", className: hidden ? "drop hidden" : "drop", textContent: name, title: hidden ? `${caption}, hidden` : caption, ariaPressed: String(id === selected),
    style: {
      "--size": `${Math.round(look.size * SCALE)}px`,
      color: look.text, background: look.background, "border-color": look.border,
    },
  });
  Object.assign(drop.dataset, { look: id, kind, rarity, item });
  if (look.beam && !hidden) drop.append(element("i", { style: { "--beam": BEAMS[look.beam] ?? "#fff" } }));
  return drop;
}

function group(title, drops, selected) {
  const items = drops.map((drop) => element("div", { className: "item" }, label(drop, selected), element("small", {}, drop.caption)));
  return element("section", { className: "group" }, element("h2", {}, title), element("div", { className: "items" }, ...items));
}

function sorted(drops, selected, emptyHint) {
  const groups = Map.groupBy(drops, (drop) => (drop.hidden ? "Hidden" : drop.group));
  const hidden = groups.get("Hidden");
  groups.delete("Hidden");
  if (hidden) groups.set("Hidden", hidden); // always last
  const sections = [...groups].map(([title, some]) => group(title, some, selected));
  return emptyHint ? [element("p", { className: "hint" }, emptyHint), ...sections] : sections;
}

function pile(drops, selected) {
  return drops.map((drop, i) => {
    const [x, y] = PILE_OFFSETS[i % PILE_OFFSETS.length];
    const made = label(drop, selected);
    // Not translate: that would lift the beams above the other labels.
    Object.assign(made.style, { left: `${x}px`, top: `${y}px` });
    return made;
  });
}

/** Replaces the content of target with the drops. */
export function drawDrops(target, drops, { loose, showHidden, selected, hint }) {
  const visible = drops.filter((drop) => showHidden || !drop.hidden);
  // Drawing replaces every label, so give the keyboard its place back.
  const labels = () => [...target.querySelectorAll(".drop")];
  const focused = labels().indexOf(document.activeElement);
  target.className = loose ? "pile" : "sorted";
  target.replaceChildren(...(loose ? pile(visible, selected) : sorted(visible, selected, hint)));
  if (focused >= 0) labels()[focused]?.focus();
}
