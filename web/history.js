// Remembers earlier states, so that changes can be undone. It does not know what a state contains.
import { same } from "./values.js";

const MOST_STEPS = 200;

export function createHistory(present) {
  let past = [];
  let future = [];
  let gesture = ""; // the one that is still going on

  const move = (from, to) => {
    if (!from.length) return;
    to.push(present);
    present = from.pop();
  };

  /** Ends a gesture: what comes next is a step of its own. */
  function settle() {
    if (gesture && same(present, past.at(-1))) past.pop(); // it ended where it began
    gesture = "";
  }

  return {
    get present() { return present; },
    get canUndo() { return past.length > 0; },
    get canRedo() { return future.length > 0; },
    /** Goes to a new state. All states of one gesture, such as dragging a slider, are one step. */
    record(next, during = "") {
      if (during !== gesture) settle();
      if (same(next, present)) return;
      if (!during || during !== gesture) past = [...past, present].slice(-MOST_STEPS);
      future = [];
      present = next;
      gesture = during;
    },
    settle,
    undo() {
      settle();
      move(past, future);
    },
    redo() {
      settle();
      move(future, past);
    },
  };
}
