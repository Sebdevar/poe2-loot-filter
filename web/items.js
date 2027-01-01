// Finding a single item, and choosing how to treat it.
import { element, showItemChips } from "./dom.js";

/** Fills the view with the treatments to choose from. Actions: search, treat, reset, openItem, openLook. */
export function buildItems(items, treatments, actions) {
  items.querySelector("#treatment").append(...treatments.map(({ id, label }) =>
    element("label", { className: "check" }, element("input", { type: "radio", name: "treatment", value: id }), label, element("small"))));
  items.addEventListener("input", ({ target }) => {
    if (target.name === "search") showFound(items, actions.search(target.value));
    else if (target.name === "treatment") actions.treat(target.value);
  });
  items.addEventListener("click", ({ target }) => {
    const chosen = target.closest(".found button, .item-chip");
    if (chosen) actions.openItem(chosen.value);
    else if (target.id === "ownLook") actions.openLook();
    else if (target.id === "resetItem") actions.reset();
  });
}

/** Lists what a search found. */
function showFound(items, found) {
  const rows = found.map(({ name, class: kind }) =>
    element("li", {}, element("button", { type: "button", value: name }, element("span", {}, name), element("small", {}, kind))));
  const nothing = items.elements.search.value.trim() && !rows.length;
  items.querySelector(".found").replaceChildren(...(nothing ? [element("li", {}, "No item has that in its name.")] : rows));
}

/** Shows how one item is treated, and every item that was changed. Usual has the defaults that are something special. */
export function showItem(items, name, { treatments, changed }, usual) {
  const treatment = items.querySelector("#treatment");
  treatment.hidden = !name;
  items.querySelector("#ownLook").hidden = treatments[name] !== "own";
  items.querySelector("#resetItem").hidden = !changed.includes(name);
  if (name) {
    treatment.querySelector("legend").textContent = name;
    const current = treatments[name] ?? "normal";
    for (const radio of treatment.querySelectorAll("input")) {
      radio.checked = radio.value === current;
      radio.parentElement.querySelector("small").textContent = radio.value === (usual[name] ?? "normal") ? "(the default)" : "";
    }
    items.elements.search.value = "";
    showFound(items, []);
  }
  showItemChips(items.querySelector(".changed-items"), changed);
}
