// Saves files, and receives the ones that the player opens.

const LARGEST_FILTER = 5_000_000; // bytes; finished filters are far smaller

export function saveFile({ name, text }) {
  const url = URL.createObjectURL(new Blob([text], { type: "application/octet-stream" }));
  Object.assign(document.createElement("a"), { href: url, download: name }).click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

export async function readFilter(file) {
  if (file.size > LARGEST_FILTER) throw new Error("it is too large to be a filter");
  return file.text();
}

/** Calls open with every file that the player picks with the button, or drops anywhere on the page. */
export function receiveFiles(button, picker, open) {
  button.addEventListener("click", () => picker.click());
  picker.addEventListener("change", async () => {
    if (picker.files[0]) await open(picker.files[0]);
    picker.value = ""; // so the same file can be chosen again
  });
  const hasFile = (event) => event.dataTransfer?.types.includes("Files");
  document.addEventListener("dragover", (event) => {
    if (hasFile(event)) event.preventDefault();
  });
  document.addEventListener("drop", (event) => {
    if (!hasFile(event)) return;
    event.preventDefault();
    if (event.dataTransfer.files[0]) open(event.dataTransfer.files[0]);
  });
}
