---
name: filter-syntax
description: Path of Exile 2 loot filter syntax, matching rules and known traps. Use when writing, editing, reviewing or explaining any .filter file or Show/Hide block, or when asked whether a filter can do something.
---

# Path of Exile 2 filter syntax

Read `docs/syntax.md` for keywords and values, and `docs/game-behaviour.md` for matching rules and traps. For "can a filter do X?", read `docs/feasibility.md`.

Before writing a block:

1. Look up every name: `go run ./cmd/lootfilter find "<word>"`. It searches item names and classes. Never write names from memory, since many changed in 1.0.
2. Use `==` and quotes for names unless a partial match is the point. If it is, run `find` to see everything it catches.
3. Put specific blocks above general ones. The first match wins.
4. Use `Continue` only for decoration that later blocks may build on.

Pattern:

```
Show # why this block exists
    Class == "Boots"
    Rarity Rare
    ItemLevel >= 75
    SetFontSize 40
```

Then lint the file. A warning that a condition is "not confirmed to work in PoE2" means the user has to test it in game before anything depends on it.
