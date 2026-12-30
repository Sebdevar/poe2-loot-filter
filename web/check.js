// Shows what the filter does with an item copied from the game.
import { element } from "./dom.js";
import { label } from "./ground.js";

/** Shows the answer of the engine, or why there is none. */
export function showCheck(check, { checked, problem = "" }) {
  const words = problem && `${problem[0].toUpperCase()}${problem.slice(1)}.`;
  check.querySelector(".warnings").replaceChildren(...(words ? [element("p", {}, words)] : []));
  const answer = check.querySelector(".checked");
  answer.hidden = !checked;
  if (!checked) return;
  const { drop, rule, facts, item } = checked;
  check.querySelector(".patch").replaceChildren(label(drop));
  check.querySelector(".verdict").textContent = `${drop.hidden ? "Hidden" : "Shown"} by this rule: ${rule}`;
  check.querySelector(".facts").textContent = `Read from the item: ${facts}`;
  const { look, treat } = check.elements;
  look.value = drop.look;
  treat.value = item;
  treat.hidden = !item;
}
