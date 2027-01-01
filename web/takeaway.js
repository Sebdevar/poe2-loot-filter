// The ways to take the filter along: into the game's folder, as a download, or as a link.
import { saveFile } from "./files.js";
import { offer, offerLink, tell } from "./finish.js";
import { NO_FOLDER, OTHER_FILE, chooseFolder, saveToFolder } from "./folder.js";
import { makeLink } from "./link.js";

export function createTakeaway(finish, session, ask) {
  /** Does something that can fail, and then tells the player why. */
  const attempt = (action) => async () => {
    try {
      await action();
    } catch (error) {
      tell(finish, `Nothing saved: ${error.message}.`);
    }
  };

  async function save(options) {
    const file = ask("download", session.settings);
    const outcome = await saveToFolder(file, options);
    if (outcome === NO_FOLDER) {
      offer(finish, "Choose the folder Documents\\My Games\\Path of Exile 2. You only do this once.", "Choose folder", attempt(chooseAndSave));
    } else if (outcome === OTHER_FILE) {
      offer(finish, `The folder already has another ${file.name}. Change the file name to keep both.`, "Replace it", attempt(() => save({ replace: true })));
    } else {
      tell(finish, `Saved ${file.name}. In the game, press the round arrow next to Item Filter, and make sure this filter is chosen.`);
    }
  }

  async function chooseAndSave() {
    if (await chooseFolder()) await save();
  }

  return {
    save: attempt(() => save()),
    download: attempt(() => {
      const file = ask("download", session.settings);
      saveFile(file);
      tell(finish, `Downloaded ${file.name}. Move it to the game's folder, then press reload in the game. “How to use it in the game” shows where.`);
    }),
    async copyLink() {
      const link = await makeLink(session.settings);
      try {
        await navigator.clipboard.writeText(link);
        tell(finish, "Link copied. It contains all your settings.");
      } catch {
        offerLink(finish, link);
      }
    },
  };
}
