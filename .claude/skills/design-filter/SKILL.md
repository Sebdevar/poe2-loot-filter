---
name: design-filter
description: Interviews a player about how they play and creates their Path of Exile 2 loot filter, including the accent colour. Use when the user wants to start, design or rethink a filter, make one for a friend or another character, choose an accent colour, or asks what a filter should show or hide.
---

# Design a filter

Every filter belongs to one character and has its own folder. Never change someone's filter while making another one.

First find out who it is for. For a friend, the user may be passing answers along, so offer the questions as one short message they can forward. Otherwise ask one at a time.

## 1. Ask

Skip what is already answered.

1. Class, level or stage, and how they play. Which weapons and off-hands?
2. Which defences: the goal, and what else is fine?
3. Trade or self-found?
4. What are they tired of seeing? This sets how much to hide:

   | `-hide` | Hides, unless it has sockets or quality |
   |---|---|
   | `white-and-offbuild` (default) | White gear, and magic gear for other builds |
   | `white` | White gear |
   | `nothing` | Nothing |

5. What would hurt to miss? Everything else is shown anyway, so this is about what should be loud.
6. Which accent colour? Run `go run ./cmd/lootfilter preview -accents`, look at the result, and share it as a picture. Mention clashes from `docs/style-guide.md`.
7. Can they test in game and send screenshots?

Do not ask about sizes, sounds or beams up front. The defaults were tuned in game, and reacting to a real drop is easier.

## 2. Create

Name the folder after the character or build, such as `frost-witch`. The repository is public: never write a person's name, account or other personal details.

```
go run ./cmd/lootfilter new frost-witch -gear "Wands,Foci" -defences "energy-shield" -accent purple -hide white
go run ./cmd/lootfilter build frost-witch
go run ./cmd/lootfilter preview frost-witch
```

- `-gear`: exact class names, comma separated. A wrong one lists the choices.
- `-defences`: `armour`, `evasion`, `energy-shield`, or two joined with `+`. The goal comes first and is the loudest.
- `-text`: own text colours, such as `rare=#ff9ad5,magic=#80a0ff`. Kinds: rare, magic, white, unique, currency, gem, quest.
- `-icon`: minimap shape for the build's rares, `Diamond` by default.

Then:

1. Fill in the rest of `filters/<name>/preferences.md` in the player's own words.
2. Add the drops they would hate to lose to `expect.json`.
3. For wishes the options do not cover, edit the files in `filters/<name>/` with the `change-filter` skill. Change `internal/starter/rules.go` only when every future filter should get it.
4. Currency tiers follow prices from the date in `10-currency.filter`. If that is weeks old or another league, look up current prices and tell the user what moved.
5. Say plainly what is hidden, and point out choices that can cost loot.

## 3. Hand over

For the user: ask, then `build <name> -install`.

For a friend: do not install it in the user's game folder unless the user wants to test it. Send `dist/<name>.filter` and these steps:

1. Put the file in `Documents\My Games\Path of Exile 2`. If Documents is synced with OneDrive, that is the Documents folder inside OneDrive.
2. In the game: Options, Game, Item Filter. Press reload, then pick it.
3. If there is an error, send back the exact text. Otherwise send a screenshot of a pile of drops.

This is for PC. Consoles can only use filters followed on the website.

The filter passes the checks, but only their game can prove it works. Handle feedback with `change-filter` and send a new file.
