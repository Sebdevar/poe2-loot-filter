# What is feasible

## Ready now

| What | How |
|---|---|
| Correct item, class and modifier names for the live patch | `data/`, `find`, `refresh` |
| Catching syntax errors, typos, renamed and removed items | `lint` |
| Asking "what happens to this item?" without the game | `explain` |
| Protecting important drops from accidental changes | `expect.json` |
| Splitting a filter into readable parts | `build` |
| Hiding more as a character grows | "How much to hide" in the web page, from `internal/starter/strictness.go` |

## Possible later

| Idea | Notes |
|---|---|
| Price-based tiers | poe.ninja serves current PoE2 prices per league as JSON. Tested 2026-12-30 with `https://poe.ninja/poe2/api/economy/exchange/current/overview?league=Conquerors%20of%20Wraeclast&type=Currency`. It is not an official or documented service, so fetch rarely and expect it to change |
| Named colours and styles | A small substitution step in `build`. Worth it once the same colours repeat |
| Highlighting gear for one build | `HasExplicitMod` for identified items, `UnidentifiedItemTier` and base types for the rest |
| Custom sounds | `CustomAlertSound` with files next to the filter. `build --install` does not copy sounds yet |
| Use on console | Upload the built file on the Path of Exile website and follow it |

## Not possible

| What | Why |
|---|---|
| Validating through the official interface | It exists (`POST /item-filter?validate=true`) but needs a registered application, and Grinding Gear Games says it cannot process new applications right now |
| Filtering on modifier values or rolls | There is no such condition. `HasExplicitMod` sees names, not numbers |
| Filtering unidentified items by their modifiers | Only `UnidentifiedItemTier` is available |
| Changing the shape of labels, or using images in them | A label is always a rectangle. Only its size, text colour, border colour, background colour and transparency can change |
| Live prices inside the filter | A filter is a static file. New prices need a rebuild and a reload |
| Reading or changing the running game | Against the terms of use, and grounds for account termination |
