// Shows what the filter does with an item copied from the game.
import { readNumber, showWarnings, write } from "./dom.js";
import { label } from "./ground.js";

/** Actions: check, openDrop, openItem. Check gets the area level only if the player gave a new one. */
export function buildCheck(check, { min, max }, areaLevel, actions) {
  const { text, area } = check.elements;
  Object.assign(area, { min, max, value: areaLevel });
  text.addEventListener("input", () => actions.check());
  area.addEventListener("input", () => actions.check(readNumber(area)));
  check.addEventListener("click", ({ target }) => {
    if (target.closest(".drop") || target.name === "look") actions.openDrop(check.querySelector(".drop"));
    else if (target.name === "treat") actions.openItem(target.value);
  });
}

/** Shows the answer of the engine, or why there is none. */
export function showCheck(check, { checked, problem = "", usesLevels }) {
  check.querySelector("#area").hidden = !usesLevels;
  showWarnings(check.querySelector(".warnings"), problem ? [`${problem[0].toUpperCase()}${problem.slice(1)}.`] : []);
  const answer = check.querySelector(".checked");
  answer.hidden = !checked;
  write(check.querySelector(".verdict"), checked ? `${checked.drop.hidden ? "Hidden" : "Shown"} by this rule: ${checked.rule}` : "");
  write(check.querySelector(".assumed"), checked?.note ?? "");
  if (!checked) return;
  const { drop, facts, item } = checked;
  check.querySelector(".patch").replaceChildren(label(drop));
  check.querySelector(".facts").textContent = `Read from the item: ${facts}`;
  const { look, treat } = check.elements;
  look.textContent = drop.hidden ? "Show drops like this" : "Hide drops like this, or change their look";
  treat.value = item;
  treat.hidden = !item;
}
