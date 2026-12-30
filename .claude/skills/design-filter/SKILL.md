---
name: design-filter
description: Interviews the user about how they play and turns the answers into a plan for a new Path of Exile 2 loot filter. Use when the user wants to start, design or rethink a filter, or asks what their filter should show or hide.
---

# Design a filter

The user wants their own filter, not a generic one. The result is a filled in `docs/preferences.md` and an agreed block order. No filter code until the order is agreed.

1. Read `docs/preferences.md`. Only ask about what is empty or what the user wants to change.
2. Ask one question at a time, most decisive first: stage of the game, then trade or self-found, then what they are tired of seeing, then what they are afraid of missing. Leave colours and sounds for last.
3. Write each answer in `docs/preferences.md` in the user's own words.
4. Propose the block order as a short table: file, what it catches, show or hide, how loud. A usual shape:

   | File | Catches |
   |---|---|
   | `10-always.filter` | Things that must never be hidden |
   | `20-currency.filter` | Currency by importance |
   | `30-uniques.filter` | Uniques |
   | `40-gear.filter` | Gear for this character |
   | `80-hide.filter` | Known junk, listed explicitly |
   | `90-unknown.filter` | Everything else, shown loudly |

5. Point out choices that can cost them loot, such as hiding by default.
6. Once agreed, list the drops they would hate to lose. These become `expect.json`.
7. Continue with the `change-filter` skill, one file at a time, so the user can try each step in game.

If they want tiers by price, see "Price-based tiers" in `docs/feasibility.md`. It is not built yet.
