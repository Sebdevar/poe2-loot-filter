// The end of the side: what the filter hides, its name, and how to take it along.
import { element, write } from "./dom.js";

/** Actions: rename, save, download, copyLink. Only some browsers can save. */
export function buildFinish(finish, canSave, actions) {
  for (const part of finish.querySelectorAll(".can-save")) part.hidden = !canSave;
  const download = finish.querySelector("#download");
  if (!canSave) Object.assign(download, { className: "main", textContent: "Download filter" });
  finish.elements.name.addEventListener("input", ({ target }) => actions.rename(target.value.trim()));
  finish.addEventListener("submit", canSave ? actions.save : actions.download);
  download.addEventListener("click", actions.download);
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

/** Tells something, with a button for what the player can do about it. */
export function offer(finish, message, label, action) {
  const button = element("button", { type: "button", className: "link" }, label);
  button.addEventListener("click", action);
  finish.querySelector("#result").replaceChildren(message, " ", button);
}

/** Shows a link to copy by hand, if the browser does not let the page do it. */
export function offerLink(finish, link) {
  const field = element("input", { className: "shared-link", value: link, readOnly: true, ariaLabel: "Link to this filter" });
  finish.querySelector("#result").replaceChildren("Copy this link. It contains all your settings.", field);
  field.select();
}
