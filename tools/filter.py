"""Command line for the loot filter workspace. Run with -h for the commands."""
import argparse
import sys
from pathlib import Path

from poefilter import build as builder
from poefilter import data
from poefilter.explain import explain
from poefilter.lint import lint
from poefilter.refresh import refresh


def show(problems, quiet=False):
    for p in problems:
        if p.level == "error" or not quiet:
            print(f"  line {p.line}: {p.level}: {p.message}")
    errors = sum(p.level == "error" for p in problems)
    print(f"{errors} error(s), {len(problems) - errors} warning(s)")
    return 1 if errors else 0


def cmd_find(a):
    word, (_, removed) = a.text.lower(), data.patches()
    hits = [(n, i) for n, i in data.items().items()
            if word in n.lower() or any(word in c.lower() for c in i["classes"])]
    for name, i in hits[:a.limit]:
        gone = f"  REMOVED in {removed[name]}" if name in removed else ""
        print(f"{name}  [{', '.join(i['classes'])}]  drop level {i['drop_level']}  {i['w']}x{i['h']}{gone}")
    print(f"{len(hits)} match(es)" + (f", first {a.limit} shown" if len(hits) > a.limit else ""))
    return 0 if hits else 1


def cmd_lint(a):
    return show(lint(Path(a.file).read_text(encoding="utf-8-sig")), a.errors)


def cmd_explain(a):
    if any("=" not in p for p in a.property):
        raise ValueError("properties look like Name=Value, for example AreaLevel=70")
    got = explain(Path(a.file).read_text(encoding="utf-8-sig"), dict(p.split("=", 1) for p in a.property))
    for b in got["blocks"]:
        print(f"line {b.line}: {b.kind}{' (Continue)' if b.continues else ''}  {b.comment}")
    print(f"result: {got['result']}" + (" (no block matched, the game shows it)" if not got["blocks"] else ""))
    for keyword, value in got["style"].items():
        print(f"  {keyword} {value}")
    if got["assumed"]:
        print(f"assumed zero, False or Normal for: {', '.join(got['assumed'])}")
    return 0


def cmd_build(a):
    out, problems, failures = builder.build(data.ROOT / "filters" / a.name, data.ROOT / "dist")
    show(problems)
    for f in failures:
        print(f"  expectation failed: {f}")
    if out is None:
        print("not built")
        return 1
    print(f"built {out}")
    if a.install:
        print(f"installed {builder.install(out)}")
    return 0


def cmd_refresh(a):
    print("\n".join(refresh()))
    return 0


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(required=True)

    def add(name, run, text):
        p = sub.add_parser(name, help=text)
        p.set_defaults(run=run)
        return p

    p = add("find", cmd_find, "search base types by name or class")
    p.add_argument("text")
    p.add_argument("--limit", type=int, default=40)
    p = add("lint", cmd_lint, "check a .filter file")
    p.add_argument("file")
    p.add_argument("--errors", action="store_true", help="hide warnings")
    p = add("explain", cmd_explain, "show which blocks an item hits")
    p.add_argument("file")
    p.add_argument("property", nargs="+", help='such as BaseType="Exalted Orb" AreaLevel=70')
    p = add("build", cmd_build, "join, lint and test filters/<name>/ into dist/")
    p.add_argument("name")
    p.add_argument("--install", action="store_true", help="also copy it to the game folder")
    add("refresh", cmd_refresh, "update game data and check the syntax page for changes")

    sys.stdout.reconfigure(encoding="utf-8")
    a = parser.parse_args()
    try:
        return a.run(a)
    except (ValueError, OSError) as error:
        print(f"error: {error}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
