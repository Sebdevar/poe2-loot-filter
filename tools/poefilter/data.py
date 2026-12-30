"""Loads the committed snapshots in data/."""
import json
from functools import lru_cache
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
DATA = ROOT / "data"


def _load(name):
    return json.loads((DATA / name).read_text(encoding="utf-8"))


@lru_cache(None)
def syntax():
    return _load("syntax.json")


@lru_cache(None)
def items():
    """Base type name -> {classes, drop_level, w, h, armour, evasion, energy_shield, ward}."""
    return _load("items.json")


@lru_cache(None)
def classes():
    return _load("classes.json")


@lru_cache(None)
def mods():
    return _load("mods.json")


@lru_cache(None)
def overrides():
    return _load("overrides.json")


@lru_cache(None)
def patches():
    """All announced (renames, removals): ({old: (new, patch)}, {name: patch})."""
    renamed, removed = {}, {}
    for f in sorted((DATA / "patches").glob("*.json")):
        p = json.loads(f.read_text(encoding="utf-8"))
        renamed.update({old: (new, p["patch"]) for old, new in p["renamed"].items()})
        removed.update({name: p["patch"] for name in p["removed"]})
    return renamed, removed
