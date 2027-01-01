// Plays the game's alert sounds, if this copy of the page has them.

const RECORDED_AT = 100; // the volume that the files stand for

/** Finds out which sounds there are. play(id, volume) does nothing for the others. */
export async function loadSounds() {
  const answer = await fetch(new URL("sounds.json", import.meta.url)).catch(() => null);
  const playable = answer?.ok ? await answer.json() : [];
  const loaded = new Map();
  let speakers; // made at the first sound, because browsers want a click before that
  let playing;
  let latest = 0;

  async function load(id) {
    const file = await fetch(new URL(`sounds/${id}.mp3`, import.meta.url));
    return speakers.decodeAudioData(await file.arrayBuffer());
  }

  async function play(id, volume) {
    const turn = ++latest;
    playing?.stop();
    playing = null;
    if (!playable.includes(id)) return;
    speakers ??= new AudioContext();
    speakers.resume(); // it can start paused
    if (!loaded.has(id)) loaded.set(id, load(id));
    try {
      const buffer = await loaded.get(id);
      if (turn !== latest) return; // the player already chose another one
      const gain = new GainNode(speakers, { gain: volume / RECORDED_AT });
      playing = new AudioBufferSourceNode(speakers, { buffer });
      playing.connect(gain).connect(speakers.destination);
      playing.start();
    } catch {
      loaded.delete(id); // try again next time
    }
  }
  return { playable, play };
}
