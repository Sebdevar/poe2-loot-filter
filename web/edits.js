// The changes that a player can make to the settings of a filter.
import { toggle, without } from "./values.js";

// The engine names the look of a single item like this.
const ITEM_LOOK = "item:";
export const itemLook = (name) => ITEM_LOOK + name;
/** The reverse of itemLook, or an empty text for any other look. */
export const itemOfLook = (look) => (look.startsWith(ITEM_LOOK) ? look.slice(ITEM_LOOK.length) : "");

/** Edits the filter of a session. The engine decides what follows from a choice. */
export function createEdits(session, ask) {
  const changeTheme = (changes, gesture) => session.change({ theme: { ...session.settings.theme, ...changes } }, gesture);

  function changeKind(kind, changes) {
    const { settings } = session;
    const kinds = { ...settings.kinds, [kind]: { ...settings.kinds[kind], ...changes } };
    session.change(ask("restore", { ...settings, kinds })); // which also leaves out what no longer says anything
  }

  return {
    rename: (name) => session.change({ name }, "name"),
    setBuild: ({ gear, defences }) => session.change({ gear, defences }),
    toggleGear: (name) => session.change({ gear: toggle(session.settings.gear, name) }),
    toggleDefence: (id) => session.change({ defences: toggle(session.settings.defences, id) }),
    setAccent: (accent, gesture) => changeTheme({ accent }, gesture),
    setText: (id, color, gesture) => changeTheme({ text: { ...session.settings.theme.text, [id]: color } }, gesture),
    resetText: () => changeTheme({ text: {} }),

    /** Shows or hides rarities of kinds of item. No rarities means what the switches in Basic are about. */
    choose: (kinds, rarities, show) => session.change(ask("choose", { settings: session.settings, kinds, rarities, show })),
    /** Hides as much as one of the steps, in place of what the player chose to show. */
    setStep: (step) => session.change(ask("step", { settings: session.settings, step })),
    /** Shows or hides flasks that are too weak by now, of every type. */
    showOutgrown: (show) => session.change(ask("outgrown", { settings: session.settings, show })),
    changeKind,
    setMagicLevel: (kind, name, lowest) =>
      changeKind(kind, { magic: { ...session.settings.kinds[kind]?.magic, [name]: lowest } }),

    changeLook(look, changes, gesture) {
      const { changes: all } = session.settings;
      session.change({ changes: { ...all, [look]: { ...all[look], ...changes } } }, gesture);
    },
    resetLook: (look) => session.change({ changes: without(session.settings.changes, look) }),
    /** Treats an item differently, or as usual without a treatment. Changes to its earlier look do not stay. */
    treat(name, treatment) {
      const { items, changes } = session.settings;
      const others = without(items, name);
      session.change({
        items: treatment ? { ...others, [name]: treatment } : others, changes: without(changes, itemLook(name)),
      });
    },
  };
}
