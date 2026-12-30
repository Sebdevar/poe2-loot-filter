# Filter syntax

Official page: https://www.pathofexile.com/item-filter/about (checked 2026-12-30). The same page covers both games.
The machine-readable version used by the linter is `data/syntax.json`.

## Structure

```
Show # a comment
    BaseType == "Exalted Orb"
    SetFontSize 45
```

| Block | Meaning |
|---|---|
| `Show` | Show matching items |
| `Hide` | Hide matching items |
| `Minimal` | Ruthless filters only |
| `Continue` | Line inside a block: apply this block, then keep looking for more matches |
| `Import "file.filter" [Optional]` | Pull in another file. `Optional` skips it when missing |

Operators: `=` (default), `!` or `!=`, `<`, `<=`, `>`, `>=`, and `==` for an exact match.

## Conditions known to work in PoE2

Marked "PoE2-only" on the official page, or used by a current published PoE2 filter.

| Condition | Value |
|---|---|
| `BaseType` | Item name. Partial unless `==` |
| `Class` | Class name, see `data/classes.json`. Partial unless `==` |
| `Rarity` | `Normal` `Magic` `Rare` `Unique`, one or several, or with `<` `>` |
| `AreaLevel` | Level of the area where it dropped |
| `ItemLevel` | Item level |
| `UnidentifiedItemTier` | Tier of an unidentified item, higher is better |
| `Quality`, `Sockets`, `StackSize`, `GemLevel`, `WaystoneTier` | Number |
| `Width`, `Height` | Inventory slots |
| `BaseArmour`, `BaseEvasion`, `BaseEnergyShield` | Number |
| `HasExplicitMod` | `HasExplicitMod >=1 "name" "name"`. The number counts how many of them are present |
| `Identified`, `Corrupted`, `TwiceCorrupted`, `Mirrored`, `AnyEnchantment` | `True` or `False` |
| `AlwaysShow`, `IsVaalUnique`, `HasVaalUniqueMod` | `True` or `False`. PoE2 only |

## Documented, but unconfirmed for PoE2

The page does not say which conditions belong only to the first game. The linter warns about these until one is tested in game.

- Plausible and useful: `DropLevel`, `BaseWard`, `BaseDefencePercentile`, `HasImplicitMod`, `HasEnchantment`, `CorruptedMods`, `FracturedItem`, `Exceptional`, `Fated`, `Vestigial`, `Imbued`
- Tied to systems of the first game: `LinkedSockets`, `SocketGroup`, `MapTier`, influence, Shaper, Elder, Blight, Synthesis, cluster jewel conditions and similar

Once one is confirmed, change its `poe2` value to `"in-use"` in `data/syntax.json`.

## Actions

| Action | Values |
|---|---|
| `SetFontSize` | 1 to 45 |
| `SetTextColor`, `SetBorderColor`, `SetBackgroundColor` | Red Green Blue [Alpha], each 0 to 255 |
| `PlayAlertSound`, `PlayAlertSoundPositional` | Sound 1 to 16, [volume 0 to 300], or `None` |
| `CustomAlertSound`, `CustomAlertSoundOptional` | `"file.mp3"` [volume]. Several files separated by `;` picks one at random. The Optional form ignores a missing file |
| `DisableDropSound`, `EnableDropSound` | No value |
| `DisableDropSoundIfAlertSound`, `EnableDropSoundIfAlertSound` | No value |
| `MinimapIcon` | Size 0 (largest) to 2, colour, shape, or `-1` for none |
| `PlayEffect` | Colour [`Temp`], or `None`. `Temp` shows the beam only while the item drops |

Colours: Red Green Blue Brown White Yellow Cyan Grey Orange Pink Purple

Shapes: Circle Diamond Hexagon Square Star Triangle Cross Moon Raindrop Kite Pentagon UpsideDownHouse
