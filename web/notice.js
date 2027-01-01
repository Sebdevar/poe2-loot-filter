// Says that another filter of the player is put aside, and offers it back.

const MESSAGES = {
  link: "This filter came from a link. Your earlier one is safe.",
  reset: "You started over. Your earlier filter is safe.",
  file: "You opened a filter. Your earlier one is safe.",
};

/** Actions: takeBack, forget. */
export function buildNotice(notice, actions) {
  notice.querySelector("#restoreKept").addEventListener("click", actions.takeBack);
  notice.querySelector("#forgetKept").addEventListener("click", actions.forget);
}

export function showNotice(notice, kept) {
  const message = MESSAGES[kept?.reason];
  notice.hidden = !message;
  notice.querySelector("span").textContent = message ?? "";
}
