# Path of Exile 2 loot filter

A workspace for writing Path of Exile 2 (PoE2) loot filters for my friends and me, with Claude Code skills to help.
The first one, `duelist`, was tuned in game. New ones start from the same design, with their own gear, defences and accent colour.

Written in Go, using only the standard library. Needs Go 1.25 or newer.

## Commands

```
go run ./cmd/lootfilter find "exalted"              # look up exact item names and classes
go run ./cmd/lootfilter lint path/to/x.filter       # check syntax, values and item names
go run ./cmd/lootfilter explain x.filter BaseType="Exalted Orb" AreaLevel=70   # which block does this item hit?
go run ./cmd/lootfilter new frost-witch -gear "Wands,Foci" -defences "energy-shield" -accent purple   # start a filter
go run ./cmd/lootfilter preview -accents            # draw every accent colour in dist/preview.html
go run ./cmd/lootfilter preview <name> <name>       # compare built filters side by side
go run ./cmd/lootfilter build <name>                # join filters/<name>/ into dist/, lint it, run its expectations
go run ./cmd/lootfilter build <name> --install      # same, then copy it to the game folder
go run ./cmd/lootfilter refresh                     # update item data after a game patch
go test ./...                                       # test the tooling
```

## Skills

| Say something like | Skill |
|---|---|
| "Let's design my filter", "make one for a friend who plays a witch, in purple" | `design-filter` |
| "Hide white boots", "why can't I see X?", "the filter won't load" | `change-filter` |
| "There's a new patch" | `refresh-game-data` |
| (loaded when writing filter code) | `filter-syntax` |

## Layout

| Path | What |
|---|---|
| `filters/` | Filter sources, one folder per filter |
| `data/` | Item, class and modifier names from the game, plus the official syntax as data |
| `docs/` | Syntax, game behaviour, style guide, what is feasible, sources |
| `cmd/lootfilter/` | The command line tool |
| `internal/` | Its packages: `filter` (parse, check, simulate), `gamedata`, `starter` (new filters), `preview`, `workspace` (build, install) |
| `dist/` | Built filters (not committed) |

The item, class and modifier lists in `data/` come from the [RePoE export](https://github.com/repoe-fork/poe2), under the MIT licence in `data/LICENSE-repoe.txt`. Game content belongs to Grinding Gear Games.

Not affiliated with or endorsed by Grinding Gear Games.
