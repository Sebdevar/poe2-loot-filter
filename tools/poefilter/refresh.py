"""Updates data/ from the RePoE export and reports drift in the official syntax page."""
import hashlib
import json
import re
import urllib.request
from concurrent.futures import ThreadPoolExecutor

from . import data

EXPORT = "https://repoe-fork.github.io/poe2/"
SKIP_CLASSES = {"", "Hidden Items", "Microtransactions"}
# The export has no display name for these. Published filters match them as "Skill Gems".
UNNAMED_CLASSES = {"Meta Skill Gem": "Skill Gems"}
DEFENCES = ("armour", "evasion", "energy_shield", "ward")


def fetch(url):
    request = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0 (personal filter tool)"})
    with urllib.request.urlopen(request, timeout=50) as response:
        return response.read().decode("utf-8")


def trim_items(base_items, item_classes):
    """Keep only what a filter can test, keyed by the name the filter uses."""
    out = {}
    for raw in base_items.values():
        name, cls = raw["name"], item_classes.get(raw["item_class"], {}).get("name", "")
        cls = cls or UNNAMED_CLASSES.get(raw["item_class"], "")
        if not name or "DNT" in name or "UNUSED" in name or cls in SKIP_CLASSES:
            continue
        entry = {"classes": [cls], "drop_level": raw["drop_level"],
                 "w": raw["inventory_width"], "h": raw["inventory_height"]}
        for key in DEFENCES:
            if raw["properties"].get(key):
                entry[key] = raw["properties"][key]["min"]
        old = out.get(name)
        if old is None:
            out[name] = entry
            continue
        # One name can cover several items. A quest item must not hide the real drop.
        first, second = (entry, old) if old["classes"][0] == "Quest Items" else (old, entry)
        first["classes"] += [c for c in second["classes"] if c not in first["classes"]]
        if first["classes"][0] == second["classes"][0]:
            first["drop_level"] = min(first["drop_level"], second["drop_level"])
        out[name] = first
    return dict(sorted(out.items()))


def trim_mods(mods):
    return sorted({m["name"] for m in mods.values() if m.get("name")
                   and m["domain"] in ("item", "desecrated") and m["generation_type"] in ("prefix", "suffix")})


def read_page(html):
    """Return ({keyword: badge}, fingerprint) from the official syntax page."""
    keywords, digest = {}, hashlib.sha256()
    for chunk in html.split('item-filter-document-body"')[1:]:
        name = re.search(r'item-filter-document-name">\s*([^<]*?)\s*<', chunk)
        if not name or not name[1][:1].isalpha():
            continue
        badge = re.search(r"corner-ribbon[^>]*>\s*([^<]*?)\s*<", chunk[:name.start()])
        keywords[name[1]] = badge[1] if badge else ""
        content = chunk[:chunk.rfind("</pre>")]
        digest.update(" ".join(re.sub(r"<[^>]+>", " ", content).split()).encode())
    return keywords, digest.hexdigest()[:16]


def lines(value):
    """JSON with one entry per line, so patch diffs stay readable."""
    if isinstance(value, dict):
        body = [f" {json.dumps(k, ensure_ascii=False)}: {json.dumps(v, ensure_ascii=False)}" for k, v in value.items()]
        return "{\n" + ",\n".join(body) + "\n}\n"
    return "[\n" + ",\n".join(f" {json.dumps(v, ensure_ascii=False)}" for v in value) + "\n]\n"


def diff(label, old, new):
    old, new = set(old), set(new)
    return [f"+ {label}: {n}" for n in sorted(new - old)] + [f"- {label}: {n}" for n in sorted(old - new)]


def refresh():
    """Rewrite items, classes, mods and game version. Return a list of report lines."""
    syntax = data.syntax()
    names = [EXPORT + n for n in ("version.txt", "base_items.min.json", "item_classes.min.json", "mods.min.json")]
    with ThreadPoolExecutor() as pool:
        version, base, classes, mods, page = pool.map(fetch, [*names, syntax["source"]])
    classes = json.loads(classes)
    new = {"items": trim_items(json.loads(base), classes), "mods": trim_mods(json.loads(mods))}
    new["classes"] = sorted({c for i in new["items"].values() for c in i["classes"]})
    if len(new["items"]) < 1000 or len(new["mods"]) < 500:
        raise ValueError("the export looks incomplete; nothing was changed")
    report = [f"game data version {version.strip()}"]
    for key, label in (("classes", "class"), ("items", "base type"), ("mods", "modifier")):
        path = data.DATA / f"{key}.json"
        old = json.loads(path.read_text(encoding="utf-8")) if path.exists() else []
        report += diff(label, old, new[key])
        path.write_text(lines(new[key]), encoding="utf-8", newline="\n")
    (data.DATA / "game.json").write_text(
        lines({"version": version.strip(), "source": EXPORT}), encoding="utf-8", newline="\n")
    keywords, sha = read_page(page)
    known = [*syntax["blocks"], *syntax["conditions"], *syntax["actions"]]
    report += diff("SYNTAX keyword (update data/syntax.json by hand)", known, keywords)
    if sha != syntax["page_sha"]:
        report.append(f"SYNTAX page text changed: review it, then set page_sha to {sha}")
    return report
