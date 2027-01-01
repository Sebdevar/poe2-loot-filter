# Other filter makers, and what to learn from them

Each site was visited once, on 2027-01-01, on a computer and without an account. Sites change: check again before relying on a detail. Click counts come from one visit by a tool, not from tests with players.

Reading other tools to learn is fine. Copying their filter blocks, looks or sounds is not.

## What was seen

| | [FilterBlade](https://www.filterblade.xyz) | [PoE2 Filters](https://poe2filters.com) | [Lootfilter](https://editor.lootfilter.com) |
|---|---|---|---|
| Start | Pick a class, and it picks fitting weapons and armour. 7 clicks to a file | Three questions, 5 clicks to a file. Does not ask about armour | Empty: the player writes every rule |
| "Hide normal rings" | No single switch found. Searching "rings" gives about 57 results | About 13 clicks. A new rarity condition starts at "at least Rare", so the hide rule hides rare rings | 15 clicks and 3 searches. A chosen class is lost without a word if "Add" is not pressed |
| "Why is this hidden?" | Names the rule of a shown item. Hidden items said "No active rule matches this item" | Names the exact rule, as filter text | No way to ask found |
| Undo | None found | Yes, until the page reloads | None found |
| After a reload | Offers the saved work for about 8 seconds, then shows the default. The offer returns on the next reload | Work is kept | Work is gone |
| Preview | Random loot, with hidden items struck through | Real rules decide, but it opens on the endgame for a levelling filter too | Made from the rules, not from real items |
| Best at | Class choice, editing a look in place, search | Fast start, item tester, saving straight into the game folder | Colour schemes with a contrast limit |

## Where this project should be better

1. **A simple wish is one step.** Hiding normal rings is one click in the Advanced grid.
2. **Nothing gets lost.** Every change can be undone, and work survives a reload.
3. **Honest answers.** "Check a drop" names the rule for hidden drops too, and says what it had to assume.
4. **The preview shows what the filter really does**, on both sides of a level limit.
5. **No account, no advertising, no jargon without an explanation.**

## Where they are ahead

| Idea | Seen at | Notes |
|---|---|---|
| Choosing a class picks usual weapons and armour | FilterBlade | Fewer choices for a new player. Needs facts about classes that `data/` does not have yet |
| Saving straight into the game folder | PoE2 Filters | Only in Chrome and Edge. Would remove the hardest step for a new player |
| Strictness: hide more as the character grows | FilterBlade, PoE2 Filters | See `docs/feasibility.md` |
| Showing the filter text | AnnulFilter (beta) | For players who want to check or learn |
| Ready-made colour schemes | Lootfilter, PoE2 Filters | The accent colour covers part of this |

## Not checked

Files and filters were not tried in the game. Accounts, paid features, desktop apps, console use and portrait screens were not looked at. Searches found almost no opinions of players about these tools, so none are claimed here.
