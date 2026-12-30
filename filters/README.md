# Filter sources

One folder per filter. `build` joins its `.filter` files in name order, and order decides priority: the first match wins.

```
filters/<name>/
  10-currency.filter
  20-uniques.filter
  90-fallback.filter
  expect.json
```

`expect.json` lists items whose outcome must never change by accident. The build fails if one does.

```json
[
  {"item": {"BaseType": "Exalted Orb", "AreaLevel": 70}, "expect": "Show"},
  {"item": {"BaseType": "Rawhide Boots", "Rarity": "Normal", "AreaLevel": 75}, "expect": "Hide"}
]
```

Item properties use the condition names from `docs/syntax.md`. Class, size, drop level and base defences are filled in from the base type.
