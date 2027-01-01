// The end of the side: what the filter hides, its name, and how to take it along.
import { element, write } from "./dom.js";

/** Actions: rename, download, copyLink. */
export function buildFinish(finish, actions) {
  finish.elements.name.addEventListener("input", ({ target }) => actions.rename(target.value.trim()));
  finish.addEventListener("submit", actions.download);
  finish.querySelector("#copyLink").addEventListener("click", actions.copyLink);
}

/** Shows the filter, and takes away the message about what was done before. */
export function showFinish(finish, { name, summary }) {
  const field = finish.elements.name;
  if (field.value.trim() !== name) field.value = name; // not while the player types a space
  write(finish.querySelector("#summary"), summary);
  tell(finish, "");
}

export function tell(finish, message) {
  finish.querySelector("#result").textContent = message;
}

/** Shows a link to copy by hand, if the browser does not let the page do it. */
export function offerLink(finish, link) {
  const field = element("input", { className: "shared-link", value: link, readOnly: true, ariaLabel: "Link to this filter" });
  finish.querySelector("#result").replaceChildren("Copy this link. It contains all your settings.", field);
  field.select();
}
