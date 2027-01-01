# Path of Exile 2 item filters

A workspace for writing item filters for Path of Exile 2 (PoE2), which most players call loot filters, for my friends and me, with Claude Code skills to help.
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
go run ./cmd/lootfilter site -serve 127.0.0.1:8791  # the filter maker, as a web page
go run ./cmd/lootfilter refresh                     # update item data after a game patch
go test ./...                                       # test the tooling
```

## The web page

**https://poe2itemfilter.com/** (for computers, not phones)

The filter maker shows typical drops as they will look, and has three levels:

- **Basic**: pick your class to fill in its usual gear, or your own weapons, armour and an accent colour, choose how much to hide in five steps, and turn rings, flasks, charms and the like on or off.
- **Advanced**: choose which rarities show for each type of item, change text colours, and click any drop to change how it looks and sounds.
- **Expert**: set area and item levels for each type, with a separate item level for the magic ones of each weapon, hide flasks you have outgrown, and treat single items differently.

On every level, paste an item copied in the game to see which rule decides about it, and undo or redo any change (Ctrl+Z, Ctrl+Y) until you close the page. **How to use it in the game** says where the file goes and how to update it. In Chrome and Edge, **Save to game** puts it there: you choose the folder once, and the page asks before it replaces a file that it did not save last. Changes from a higher level keep counting in a lower one, and the page says so.

`site` builds it in `dist/site/`. Every push to `main` runs the checks and, if they pass, publishes it to GitHub Pages. What needs a fixed address, such as the sitemap and the picture for shared links, is in `web/root/`. It runs the same Go code as the command line, compiled to WebAssembly, so both give the same filter. Nothing a player chooses leaves their browser: the page may not contact any other site. The page remembers your settings in your browser. A downloaded filter also carries them in its last line, so the page can open it again to change it. **Copy link** gives a link that contains them; opening one never overwrites your own filter without a way back.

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
| `cmd/lootfilter-web/` | The same code for the web page |
| `web/` | The page. It draws and asks, and decides nothing about filters |
| `internal/` | The packages, see below |
| `dist/` | Built filters (not committed) |

The packages in `internal/`, from the ground up:

| Package | Job |
|---|---|
| `palette` | Colour arithmetic |
| `gamedata`, `refresh` | Load the snapshots in `data/`, update them after a patch |
| `filter` | Parse, check and simulate filters |
| `expect` | Check that drops are still shown or hidden as promised |
| `theme` | A player's accent and text colours, and warnings about them |
| `starter` | The rules and looks of a new filter |
| `look` | How a drop's label is drawn |
| `preview`, `workspace` | Compare filters in a picture, build and install them |
| `itemtext` | Read an item copied from the game |
| `maker`, `site` | Answer the web page, and build it |

The item, class and modifier lists in `data/` come from the [RePoE export](https://github.com/repoe-fork/poe2), under the MIT licence in `data/LICENSE-repoe.txt`. Game content belongs to Grinding Gear Games.

The fonts in `web/fonts/` are Alegreya SC and Alegreya Sans, under the SIL Open Font License in `web/fonts/OFL.txt`.

Not affiliated with or endorsed by Grinding Gear Games.
