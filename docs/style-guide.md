# How a filter should look and sound

Learned by testing the duelist filter in game, one screenshot at a time. The starter filter (`internal/starter/rules.go`) already follows this. Read it before changing a look.

## Each part of a label has one job

| Part | Says |
|---|---|
| Text colour | Rarity or kind. Gold: rare. Blue: magic. Copper: unique. Bone: currency. Teal: gems. Green: quest |
| Background | "For your build", in a dark tint of the accent. Everything else stays near black |
| Border | In the accent: for your build, brighter for a better match. Rare jewellery has a faint one, because any build can wear it |
| Size | Importance, in small steps: 26 for other rares, 33 for build weapons, 40 for jackpots |
| Bone background, accent text | Jackpot currency only. The one light label, so it cannot be missed |

The accent never replaces a text colour, or the player can no longer see the rarity.

For uniques, rares and magic items alike, gear carries the accent exactly when the build can use it. A test in `internal/starter` holds this.

## What went wrong before

| Tried | Reaction | Lesson |
|---|---|---|
| Bright fills, size 45, beams on rares | "Too loud and invasive" | Start small and dark. Beams only for uniques, valuable currency and, briefly, build weapons |
| Bone text on build rares | "Losing the info on the rarity" | Text colour belongs to rarity |
| Several labels told apart only by shades of red | Unique and sword looked the same | Tell labels apart by role, not by brightness |
| Strong solid fill (alpha 250) | "Way too opaque" | Dark tint, alpha around 200 |
| Strong fill made see-through (alpha 180) | Muddy over sand | Darken the colour before lowering the alpha |
| Navy fill on all magic items | Blue boxes outweighed the build's gear | Colour the text only |
| Magic text turned grey-blue | "Killed the blue" | Soften a colour, but keep its hue obvious |

## Single items

Rings, amulets, belts, jewels, flasks and charms share a look for each rarity. In the web page, each type can also have its own look for each rarity, and changes to it win over the shared one.

In the web page, a player can move any item to another currency group, give it its own look, or hide it. Such rules are written first, so nothing else can decide. An own look starts from what the item had before. For gear, a rule for one base type counts for every rarity.

## Accents

`-accent` takes red, orange, gold, green, teal, blue, purple, pink, or a code like `#7b2cbf`. The whole colour of a code counts: a darker or greyer accent gives darker or greyer borders. Backgrounds have a brightness limit, so text stays readable. `-text rare=#ff9ad5` changes a text colour, and quieter labels of that kind follow.

Red, purple and pink are the clearest. The others are close to a colour that already has a meaning, and `new` and the web page say which. They work, but show the player a preview first.

Only red has been seen in game. The others are calculated to have the same brightness.

## Sounds

Claude cannot hear them, so never describe one. What the duelist player chose is the default:

| Drop | Sound and volume |
|---|---|
| Build weapons and off-hands | 16 at 75 |
| Goal armour | 11 at 55 |
| Rare jewellery and jewels | 12 at 40 |
| Uniques | 5 at 130 for the build, 5 at 110 for the rest |
| Jackpot, valuable, crafting currency | 6 at 160, 1 at 100, 2 at 40 |
| Uncut gems | 2 at 40 |

To let someone compare sounds in the game, use `filters/sound-test/`: the size of a dropped stack of Scrolls of Wisdom chooses the sound.

The web page can play them too, from `web/sounds/1.mp3` to `16.mp3`, recorded in the game at volume 100 with that filter. It offers only the sounds that are there. They belong to Grinding Gear Games: never unpack them from the game or copy them from another site, and remove them if asked.

## Trying a look

Compare options with `preview` before installing. If the player sent a screenshot, pass a clean piece of its ground with `-ground`. Look at the picture yourself, recommend one, and let the player choose. The game has the last word.
