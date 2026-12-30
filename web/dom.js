/** A button that stands for an item. */
export function itemChip(name) {
  return element("button", { type: "button", className: "chip item-chip", value: name }, name);
}

/** Creates an element. Text is always added as text, never as HTML. */
export function element(tag, properties = {}, ...children) {
  const { style = {}, ...others } = properties;
  const made = Object.assign(document.createElement(tag), others);
  for (const [name, value] of Object.entries(style)) made.style.setProperty(name, value);
  made.append(...children);
  return made;
}
