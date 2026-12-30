# Filter sources

One folder per filter, usually created with `go run ./cmd/lootfilter new`. After that it is independent: edit it freely. `build` joins its `.filter` files in name order, and order decides priority: the first match wins.

```
filters/<name>/
  10-currency.filter
  20-uniques-gems-quest.filter
  30-rares.filter
  40-plain-gear.filter
  90-everything-else.filter
  expect.json
  preferences.md
```

`preferences.md` says what the player wants. `sound-test` is not for playing: it helps to choose sounds.

`expect.json` lists items whose outcome must never change by accident. The build fails if one does.

```json
[
  {"item": {"BaseType": "Exalted Orb", "AreaLevel": 70}, "expect": "Show"},
  {"item": {"BaseType": "Rawhide Boots", "Rarity": "Normal", "AreaLevel": 75}, "expect": "Hide"}
]
```

Item properties use the condition names from `docs/syntax.md`. Class, size, drop level and base defences are filled in from the base type.
