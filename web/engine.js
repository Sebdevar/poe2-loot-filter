// Talks to the Go code, which makes every decision about the filter.

/** Loads the engine. The result asks it for something by name, and throws its error messages. */
export async function loadEngine() {
  const go = new Go(); // from wasm_exec.js
  const { instance } = await WebAssembly.instantiateStreaming(fetch(new URL("lootfilter.wasm", import.meta.url)), go.importObject);
  go.run(instance); // keeps running, so there is nothing to wait for
  return (name, settings = {}) => {
    const answer = JSON.parse(globalThis.lootfilterCall(name, JSON.stringify(settings)));
    if (answer.error) throw new Error(answer.error);
    return answer.value;
  };
}
