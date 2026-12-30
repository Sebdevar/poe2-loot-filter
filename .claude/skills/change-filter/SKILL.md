---
name: change-filter
description: Safe workflow for changing, building, installing and debugging a Path of Exile 2 loot filter in this repo. Use when the user wants an item shown, hidden, recoloured or given a sound, asks why an item is or is not visible, or says the filter fails to load.
---

# Change or debug a filter

Load the `filter-syntax` skill before writing blocks.

## Change

1. Make sure which filter it is about, since there can be several. Read `preferences.md` and the other files in `filters/<name>/`. For a change in look or sound, also read `docs/style-guide.md`.
2. See what happens today: `go run ./cmd/lootfilter explain dist/<name>.filter BaseType="..." Rarity=Rare AreaLevel=70`. If `dist/` is empty, build first.
3. Add the wanted outcome to `filters/<name>/expect.json`, for the item itself and for one similar item that must not change.
4. Build. It should fail on the new expectation. If it passes, the filter already does this: tell the user. Changes in look only cannot be expected this way, so compare the `explain` output and use `go run ./cmd/lootfilter preview <name>`.
5. Edit the source, then `go run ./cmd/lootfilter build <name>`. Fix errors, and explain any warning you leave.
6. For the user's own filter, ask before installing, then `go run ./cmd/lootfilter build <name> --install`. For a friend's, send them the new `dist/<name>.filter`.
7. Ask the player to press reload in the game options and say what they see. Only then is it done.
8. Record what they liked or disliked in that filter's `preferences.md`. If it would help every player, add it to `docs/style-guide.md` too.

## "Why can't I see X?" or "why is X shown?"

1. Get the item's details. Copying the item in game and pasting the text here works well.
2. Run `explain` with those details. It names the deciding block, and lists what it assumed. Supply the real value for any assumption that matters.
3. If `explain` disagrees with the game, check in this order: is the installed file the latest build, is the right filter selected and reloaded, do the settings in `docs/game-behaviour.md` explain it, is one of the "Not verified yet" points wrong? Record what you learn there.

## "It won't load"

1. Ask for the exact message and line number. The line refers to the installed file, which matches `dist/<name>.filter`.
2. Run `lint` on that file. If lint is clean, the game knows something the linter does not: fix the filter, then teach the linter and add a test.
3. If the game was just patched, use the `refresh-game-data` skill.
