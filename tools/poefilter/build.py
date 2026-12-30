"""Joins filters/<name>/*.filter into dist/<name>.filter and copies it to the game folder."""
import json
import shutil
from pathlib import Path

from . import data
from .explain import explain
from .lint import lint

MARKER = "# Built by poe2-loot-filter. Do not edit: change filters/"
GAME_DIR = Path.home() / "Documents" / "My Games" / "Path of Exile 2"


def join(source):
    parts = sorted(source.glob("*.filter"))
    if not parts:
        raise ValueError(f"no .filter files in {source}")
    version = json.loads((data.DATA / "game.json").read_text(encoding="utf-8"))["version"]
    text = f"{MARKER}{source.name}/ and rebuild.\n# Checked against game data {version}\n"
    for part in parts:
        text += f"\n# ---- {part.name} ----\n{part.read_text(encoding='utf-8-sig').strip()}\n"
    return text


def check(source, text):
    """Run filters/<name>/expect.json. Return a list of failure messages."""
    path = source / "expect.json"
    failures = []
    for case in json.loads(path.read_text(encoding="utf-8")) if path.exists() else []:
        got = explain(text, case["item"])
        shown = "Hide" if got["result"] == "Hide" else "Show"
        if shown != case["expect"]:
            at = f"dist line {got['blocks'][-1].line}" if got["blocks"] else "no block matched"
            failures.append(f"{case['item']}: expected {case['expect']}, got {shown} ({at})")
    return failures


def build(source, dist):
    """Return (path or None, lint problems, expectation failures). Writes only when all is well."""
    text = join(source)
    problems = lint(text)
    if any(p.level == "error" for p in problems):
        return None, problems, []
    failures = check(source, text)
    if failures:
        return None, problems, failures
    dist.mkdir(exist_ok=True)
    out = dist / f"{source.name}.filter"
    out.write_text(text, encoding="utf-8", newline="\n")
    return out, problems, []


def install(built, game_dir=GAME_DIR):
    if not game_dir.is_dir():
        raise ValueError(f"game folder not found: {game_dir}")
    target = game_dir / built.name
    if target.exists() and not target.read_text(encoding="utf-8-sig", errors="replace").startswith(MARKER):
        raise ValueError(f"{target} was not made by this tool; rename one of them first")
    shutil.copyfile(built, target)
    return target
