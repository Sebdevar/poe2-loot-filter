---
name: refresh-game-data
description: Updates item, class, modifier and syntax data after a Path of Exile 2 patch and repairs the filters it affects. Use when there is a new patch, league or hotfix, when a filter breaks after an update, or when an item name is missing from the data.
---

# Refresh after a patch

1. Run `python tools/filter.py refresh`. It rewrites `data/` and prints what was added or removed. If the version did not move although the game was patched, the community export is not updated yet: say so and try again later.
2. Read the official patch notes since the last file in `data/patches/`: https://pathofexile2.com/community/patch-notes. Big updates also get an "Item Filter Information" post under https://pathofexile2.com/news. Use the official page, not copies: copies miss later corrections. These pages need a browser, since plain downloads come back empty.
3. If items were renamed or removed, add `data/patches/<version>.json` in the same shape as the others. The export cannot reveal removals, because removed items stay in the data.
4. For lines starting with `SYNTAX`: open the official syntax page, update `data/syntax.json` and `docs/syntax.md`, then set `page_sha` and `checked`.
5. Run `python -m unittest discover -s tests`, then build every folder in `filters/`.
6. Tell the user what matters for their filters: broken names, new items that nothing handles, new conditions worth using. Suggest where new items go, but let them decide.
7. If the game accepts a name the export lacks, add it to `extra_base_types` in `data/overrides.json`.
