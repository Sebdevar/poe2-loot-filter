// Small helpers for plain values. None of them changes what it is given.

/** Compares what two values look like when saved. */
export const same = (one, other) => JSON.stringify(one) === JSON.stringify(other);

export function toggle(list, value) {
  return list.includes(value) ? list.filter((other) => other !== value) : [...list, value];
}

export function without(object, key) {
  const { [key]: _, ...rest } = object;
  return rest;
}
