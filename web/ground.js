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

function label({ name, hidden, label: look }) {
  const drop = element("span", {
    className: hidden ? "drop hidden" : "drop", textContent: name,
    style: {
      "--size": `${Math.round(look.size * SCALE)}px`,
      color: look.text, background: look.background, "border-color": look.border,
    },
  });
  if (look.beam && !hidden) drop.append(element("i", { style: { "--beam": BEAMS[look.beam] ?? "#fff" } }));
  return drop;
}

function group(title, drops) {
  const items = drops.map((drop) => element("div", { className: "item" }, label(drop), element("small", {}, drop.caption)));
  return element("section", { className: "group" }, element("h2", {}, title), element("div", { className: "items" }, ...items));
}

function sorted(drops, emptyHint) {
  const groups = Map.groupBy(drops, (drop) => (drop.hidden ? "Hidden" : drop.group));
  const hidden = groups.get("Hidden");
  groups.delete("Hidden");
  if (hidden) groups.set("Hidden", hidden); // always last
  const sections = [...groups].map(([title, some]) => group(title, some));
  return emptyHint ? [element("p", { className: "hint" }, emptyHint), ...sections] : sections;
}

function pile(drops) {
  return drops.map((drop, i) => {
    const [x, y] = PILE_OFFSETS[i % PILE_OFFSETS.length];
    const made = label(drop);
    // Not translate: that would lift the beams above the other labels.
    Object.assign(made.style, { left: `${x}px`, top: `${y}px` });
    return made;
  });
}

/** Replaces the content of target with the drops. */
export function drawDrops(target, drops, { loose, showHidden, hint }) {
  const visible = drops.filter((drop) => showHidden || !drop.hidden);
  target.className = loose ? "pile" : "sorted";
  target.replaceChildren(...(loose ? pile(visible) : sorted(visible, hint)));
}
