# How the game applies a filter

## Matching

1. Blocks are read top to bottom. The first match wins and reading stops.
2. All conditions in a block must match. Several values on one line mean "any of these".
3. With `Continue`, reading goes on. Later blocks override the styles they set, and the last matching `Show` or `Hide` decides.
4. An item that matches nothing is shown with the default look.
5. A block without conditions matches everything, so nothing after it is reached.

## Traps

- **Partial names.** `BaseType "Gold"` also matches every item with "Gold" in its name. Use `==`.
- **Unquoted words.** `Class One Hand Swords` means "One" or "Hand" or "Swords".
- **Shields.** Since 1.0.0 there is no Shields class. The classes are `Tower Shields`, `Crest Shields`, `Targes` and `Bucklers`. A partial `Class "Shields"` silently misses the last two.
- **Renamed items.** Old names can stop a filter from loading. `data/patches/` lists the official renames and the linter knows them.
- **Removed items.** They no longer drop but still exist in the game data, so their names look valid. The linter warns.
- **Unreleased gear.** The game data has flails, claws and axes, but a current published filter never mentions them, so they probably do not drop yet. Starter filters show them.
- **New items.** A final `Hide` with no conditions also hides whatever the next patch adds. Safer: hide known things, and give unknown things a loud look.

## Files

- Folder: `Documents\My Games\Path of Exile 2`. The extension must be `.filter`.
- Choose it in the game under Options, Game, Guidance, Item Filter. After changing the file, press reload there: the round arrow next to the name.
- Filters followed on the website land in the `OnlineFilters` subfolder.
- Consoles can only use filters followed on the website.

Settings found on this computer (2026-12-30) that change what you see:

| Setting | Value | Effect |
|---|---|---|
| `hide_all_filtered_ground_items` | `true` | "Hide Filtered Ground Items" in the options. On: hidden items are not on the ground at all. Off: only their labels are gone, the items still lie there. According to several guides, not tested here |
| `apply_item_filter_to_ritual` | `false` | Ritual rewards ignore the filter |

## Not verified yet

Test these in game, then move them up:

- Whether one unknown `BaseType` stops the whole filter from loading, or only that line. Reports differ, so the linter treats it as an error.
- Whether names are case sensitive. A current published filter has "Fist of Kalguur" where the data has "Fist Of Kalguur", which suggests they are not.
- How `!` and `!=` behave with several names. `explain` assumes "none of these".
- Whether a chat command can reload the filter. No reliable source was found for this game.
- That meta gems belong to the `Skill Gems` class. Inferred from a published filter, because the data export has no name for their class.
