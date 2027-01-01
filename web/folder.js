// Saves filters straight into the game's folder. The browser asks the player first, and only
// Chrome and Edge can do it.

const GAME_FOLDER = "Path of Exile 2";

export const canSaveToFolder = "showDirectoryPicker" in window;

// What can come of saving.
export const SAVED = "saved";
export const NO_FOLDER = "no folder";
export const OTHER_FILE = "other file"; // there is one with this name that the page did not save last

// Folders cannot be kept in localStorage, which only takes text.
const STORE = "folder";
const FOLDER = "chosen";
const LAST = "lastSaved"; // the text of the file

function finished(request) {
  return new Promise((resolve, reject) => {
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error);
  });
}

async function records(mode) {
  const opening = indexedDB.open("poe2-loot-filter");
  opening.onupgradeneeded = () => opening.result.createObjectStore(STORE);
  return (await finished(opening)).transaction(STORE, mode).objectStore(STORE);
}

const recall = async (key) => finished((await records("readonly")).get(key));
const remember = async (key, value) => finished((await records("readwrite")).put(value, key));
const forget = async (key) => finished((await records("readwrite")).delete(key));

/** For when the player turns to another filter: that one must not replace the last one unasked. */
export async function forgetLastSaved() {
  if (canSaveToFolder) await forget(LAST);
}

/** Lets the player choose the folder. Gives false if they changed their mind. */
export async function chooseFolder() {
  let folder;
  try {
    folder = await showDirectoryPicker({ id: "game", mode: "readwrite", startIn: "documents" });
  } catch (error) {
    if (error.name === "AbortError") return false;
    throw error;
  }
  if (folder.name !== GAME_FOLDER) throw new Error(`the game reads filters from “${GAME_FOLDER}”, and you chose “${folder.name}”`);
  await remember(FOLDER, folder);
  return true;
}

/** Undefined if there is no such file. */
async function readText(folder, name) {
  try {
    return await (await (await folder.getFileHandle(name)).getFile()).text();
  } catch (error) {
    if (error.name === "NotFoundError") return undefined;
    throw error;
  }
}

async function writeText(folder, name, text) {
  const file = await folder.getFileHandle(name, { create: true });
  const writer = await file.createWritable(); // the old file stays until this one is complete
  await writer.write(text);
  await writer.close();
}

/** Saves a file in the folder that the player chose, and says what came of it. */
export async function saveToFolder({ name, text }, { replace = false } = {}) {
  const folder = await recall(FOLDER);
  if (!folder) return NO_FOLDER;
  if (await folder.requestPermission({ mode: "readwrite" }) !== "granted") throw new Error("the browser was not allowed to write in that folder");
  const there = await readText(folder, name);
  if (!replace && there !== undefined && there !== text && there !== await recall(LAST)) return OTHER_FILE;
  try {
    await writeText(folder, name, text);
  } catch (error) {
    if (error.name !== "NotFoundError") throw error;
    await forget(FOLDER); // it was moved or deleted
    return NO_FOLDER;
  }
  await remember(LAST, text);
  return SAVED;
}
