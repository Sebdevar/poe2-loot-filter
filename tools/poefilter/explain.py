"""Simulates which blocks an item hits. An approximation of the game, not the game."""
import operator
import re

from . import data
from .lint import RARITIES, is_int
from .parser import parse

COMPARE = {"": operator.eq, "=": operator.eq, "==": operator.eq, "!": operator.ne, "!=": operator.ne,
           "<": operator.lt, "<=": operator.le, ">": operator.gt, ">=": operator.ge}
FROM_DATA = {"DropLevel": "drop_level", "Width": "w", "Height": "h", "BaseArmour": "armour",
             "BaseEvasion": "evasion", "BaseEnergyShield": "energy_shield", "BaseWard": "ward"}


def complete(item):
    """Fill in what the base type implies (class, size, base defences)."""
    item = {k: str(v) if not isinstance(v, list) else v for k, v in item.items()}
    unknown = set(item) - set(data.syntax()["conditions"])
    if unknown:
        raise ValueError(f"unknown item properties: {', '.join(sorted(unknown))}")
    base = data.items().get(item.get("BaseType"))
    if base is None:
        raise ValueError(f"unknown BaseType: {item.get('BaseType')}")
    item.setdefault("Class", base["classes"][0])
    item.setdefault("StackSize", "1")
    for prop, key in FROM_DATA.items():
        item.setdefault(prop, str(base.get(key, 0)))
    return item


def matches(s, item, assumed):
    kind = data.syntax()["conditions"][s.keyword]["type"]
    values = [v.text for v in s.values]
    if s.keyword not in item:
        assumed.add(s.keyword)
    if kind == "mods":
        have = item.get(s.keyword, [])
        have = have if isinstance(have, list) else have.split(";")
        counted = is_int(values[0])
        need, names = (int(values[0]), values[1:]) if counted else (1, values)
        count = sum(any(n in h for n in names) for h in have)
        return COMPARE[s.op](count, need) if counted else count >= 1
    if kind in ("class", "basetype", "text", "influence"):
        have = item.get(s.keyword, "")
        hit = any(have == v if s.op == "==" else v in have for v in values)
        return not hit if s.op in ("!", "!=") else hit
    if kind == "bool":
        return (item.get(s.keyword, "False") == values[0]) != (s.op in ("!", "!="))
    if kind == "rarity":
        have, wanted = RARITIES.index(item.get("Rarity", "Normal")), [RARITIES.index(v) for v in values]
    else:
        if any(not is_int(v) for v in values):
            raise ValueError(f"line {s.line}: explain does not support {s.keyword} {' '.join(values)}")
        have, wanted = int(item.get(s.keyword, 0)), [int(v) for v in values]
    combine = all if s.op in ("!", "!=") else any
    return combine(COMPARE[s.op](have, w) for w in wanted)


def explain(text, item):
    """Return {result, blocks, style, assumed}. result is Show/Hide, or Default if nothing matched."""
    blocks, imports, _ = parse(text)
    if imports:
        raise ValueError("explain does not follow Import; build one file instead")
    item, assumed = complete(item), set()
    syntax, hit, style = data.syntax(), [], {}
    for block in blocks:
        conditions = [s for s in block.statements if s.keyword in syntax["conditions"]]
        if not all(matches(s, item, assumed) for s in conditions):
            continue
        hit.append(block)
        style.update({s.keyword: " ".join(v.text for v in s.values)
                      for s in block.statements if s.keyword in syntax["actions"]})
        if not block.continues:
            break
    return {"result": hit[-1].kind if hit else "Default", "blocks": hit, "style": style,
            "assumed": sorted(assumed)}
