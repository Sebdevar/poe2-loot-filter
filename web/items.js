// Finding a single item, and choosing how to treat it.
import { element, itemChip } from "./dom.js";

/** Fills the view with the treatments to choose from. */
export function buildItems(items, treatments) {
  items.querySelector("#treatment").append(...treatments.map(({ id, label }) =>
    element("label", { className: "check" }, element("input", { type: "radio", name: "treatment", value: id }), label)));
}

/** Lists what a search found. */
export function showFound(items, found) {
  const rows = found.map(({ name, class: kind }) =>
    element("li", {}, element("button", { type: "button", value: name }, element("span", {}, name), element("small", {}, kind))));
  const nothing = items.elements.search.value.trim() && !rows.length;
  items.querySelector(".found").replaceChildren(...(nothing ? [element("li", {}, "No item has that in its name.")] : rows));
}

/** Shows how one item is treated, and every item that was changed. */
export function showItem(items, name, { treatments, changed }) {
  const treatment = items.querySelector("#treatment");
  treatment.hidden = !name;
  items.querySelector("#ownLook").hidden = treatments[name] !== "own";
  if (name) {
    treatment.querySelector("legend").textContent = name;
    const current = treatments[name] ?? "normal";
    for (const radio of treatment.querySelectorAll("input")) radio.checked = radio.value === current;
    items.elements.search.value = "";
    showFound(items, []);
  }
  const list = items.querySelector("#changedItems");
  list.hidden = !changed.length;
  for (const chip of list.querySelectorAll(".chip")) chip.remove();
  list.append(...changed.map(itemChip));
}
