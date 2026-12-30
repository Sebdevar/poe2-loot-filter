"""Checks a filter against the official syntax and the current game data."""
import difflib
import re

from . import data
from .parser import Problem, parse

COLOURS = "Red Green Blue Brown White Yellow Cyan Grey Orange Pink Purple".split()
SHAPES = ("Circle Diamond Hexagon Square Star Triangle Cross Moon Raindrop Kite "
          "Pentagon UpsideDownHouse").split()
RARITIES = ["Normal", "Magic", "Rare", "Unique"]
INFLUENCES = "Shaper Elder Crusader Hunter Redeemer Warlord None".split()


def is_int(text, low=None, high=None):
    if not re.fullmatch(r"-?\d+", text):
        return False
    n = int(text)
    return (low is None or n >= low) and (high is None or n <= high)


def suggest(name, pool):
    close = difflib.get_close_matches(name, pool, 1, 0.75)
    return f' (did you mean "{close[0]}"?)' if close else ""


def check_condition(s, kind):
    """Yield (level, message) for one condition."""
    texts = [v.text for v in s.values]
    if not texts:
        yield "error", f"{s.keyword} needs a value"
        return
    if kind == "number":
        for t in texts:
            if not is_int(t):
                yield "error", f"{s.keyword} needs a whole number, got {t}"
    elif kind == "bool":
        if len(texts) != 1 or texts[0] not in ("True", "False"):
            yield "error", f"{s.keyword} takes True or False"
    elif kind in ("rarity", "influence"):
        allowed = RARITIES if kind == "rarity" else INFLUENCES
        for t in texts:
            if t not in allowed:
                yield "error", f"{s.keyword}: {t} is not one of {', '.join(allowed)}"
    elif kind == "sockets":
        for t in texts:
            if not re.fullmatch(r"\d*[RGBADW]*", t):
                yield "error", f"{s.keyword}: cannot read {t}"
    elif kind == "mods":
        names = texts[1:] if is_int(texts[0]) else texts
        if s.op and not is_int(texts[0]) and s.op not in ("=", "=="):
            yield "error", f"{s.keyword} {s.op} needs a number before the names"
        if s.keyword == "HasExplicitMod":
            for n in names:
                if not any(n in m for m in data.mods()):
                    yield "warning", f'no known modifier matches "{n}"{suggest(n, data.mods())}'
    elif kind in ("class", "basetype"):
        yield from check_names(s, kind)


def check_names(s, kind):
    if s.op in ("<", ">", "<=", ">="):
        yield "error", f"{s.keyword} cannot use {s.op}"
    if len(s.values) > 1 and not any(v.quoted for v in s.values):
        yield "warning", f"{s.keyword}: unquoted words are separate values; quote multi-word names"
    exact = s.op == "=="
    renamed, removed = data.patches()
    pool = data.classes() if kind == "class" else data.items()
    label = "item class" if kind == "class" else "base type"
    for value in s.values:
        name = value.text
        if kind == "basetype" and name in data.overrides()["extra_base_types"]:
            continue
        hits = [n for n in pool if (n == name if exact else name in n)]
        if kind == "basetype" and name in renamed and name not in pool:
            new, patch = renamed[name]
            yield "error", f'"{name}" was renamed to "{new}" in {patch}'
        elif not hits and any(name.lower() == n.lower() for n in pool):
            real = next(n for n in pool if n.lower() == name.lower())
            yield "warning", f'"{name}" is spelled "{real}" in the game data (letter case)'
        elif not hits:
            yield "error", f'no {label} matches "{name}"{suggest(name, list(pool))}'
        elif kind == "basetype" and name in removed:
            yield "warning", f'"{name}" was removed from drops in {removed[name]}'
        elif not exact and name in pool and len(hits) > 1:
            others = [h for h in hits if h != name]
            yield "warning", (f'"{name}" also matches {len(others)} other {label}(s) such as '
                              f'"{others[0]}"; use == for only this one')


def check_action(s, kind):
    t = [v.text for v in s.values]
    ok = {
        "flag": lambda: t in ([], ["True"], ["False"]),  # undocumented, but real filters use it
        "font": lambda: len(t) == 1 and is_int(t[0], 1, 45),
        "color": lambda: len(t) in (3, 4) and all(is_int(x, 0, 255) for x in t),
        "sound": lambda: t == ["None"] or (len(t) in (1, 2) and is_int(t[0], 1, 16)
                                           and all(is_int(x, 0, 300) for x in t[1:])),
        "file": lambda: len(t) in (1, 2) and all(is_int(x, 0, 300) for x in t[1:]),
        "icon": lambda: t == ["-1"] or (len(t) == 3 and is_int(t[0], 0, 2)
                                        and t[1] in COLOURS and t[2] in SHAPES),
        "beam": lambda: t == ["None"] or (bool(t) and t[0] in COLOURS and t[1:] in ([], ["Temp"])),
    }[kind]()
    if s.op or not ok:
        yield "error", f"{s.keyword}: invalid value: {' '.join([s.op] * bool(s.op) + t) or '(none)'}"


def lint(text):
    blocks, _, problems = parse(text)
    syntax = data.syntax()
    keywords = [*syntax["conditions"], *syntax["actions"]]
    unconfirmed = set()
    catch_all = None
    for block in blocks:
        if catch_all:
            problems.append(Problem(block.line, "warning",
                                    f"never reached: line {catch_all} already matches every item"))
            catch_all = None
        if block.kind == "Minimal":
            problems.append(Problem(block.line, "error", "Minimal only works in Ruthless filters"))
        conditions = 0
        for s in block.statements:
            found = []
            if s.keyword in syntax["conditions"]:
                conditions += 1
                spec = syntax["conditions"][s.keyword]
                found = check_condition(s, spec["type"])
                if spec["poe2"] == "unconfirmed" and s.keyword not in unconfirmed:
                    unconfirmed.add(s.keyword)
                    problems.append(Problem(s.line, "warning",
                                            f"{s.keyword} is documented but not confirmed to work in PoE2"))
            elif s.keyword in syntax["actions"]:
                found = check_action(s, syntax["actions"][s.keyword]["type"])
            elif s.keyword != "Continue":
                found = [("error", f"unknown keyword {s.keyword}{suggest(s.keyword, keywords)}")]
            problems += [Problem(s.line, level, message) for level, message in found]
        if not conditions and not block.continues:
            catch_all = block.line
    return sorted(problems, key=lambda p: p.line)
