import json
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "tools"))

from poefilter import build, data, refresh  # noqa: E402
from poefilter.explain import explain  # noqa: E402
from poefilter.lint import lint  # noqa: E402
from poefilter.parser import parse  # noqa: E402

SAMPLE = (ROOT / "tests/fixtures/sample.filter").read_text(encoding="utf-8")


def messages(body, level=None):
    return [p.message for p in lint("Show\n" + body) if level in (None, p.level)]


class Parser(unittest.TestCase):
    def test_comment_and_operator(self):
        blocks, _, problems = parse('Show # note\n  ItemLevel>=75\n  BaseType == "A # B" C')
        self.assertEqual(problems, [])
        self.assertEqual(blocks[0].comment, "note")
        level, base = blocks[0].statements
        self.assertEqual((level.keyword, level.op, level.values[0].text), ("ItemLevel", ">=", "75"))
        self.assertEqual([v.text for v in base.values], ["A # B", "C"])

    def test_broken_lines(self):
        self.assertEqual(parse('Rarity Rare')[2][0].level, "error")
        self.assertIn("unclosed", parse('Show\nBaseType "Oops')[2][0].message)


class Lint(unittest.TestCase):
    def test_sample_is_clean(self):
        self.assertEqual(lint(SAMPLE), [])

    def test_bad_values_are_errors(self):
        for body in ("SetFontSize 46", "SetTextColor 1 2", "SetTextColor 1 2 256", "PlayAlertSound 17",
                     "MinimapIcon 3 Red Star", "MinimapIcon 0 Red Blob", "PlayEffect Mauve", "Rarity Epic",
                     "Corrupted yes", "ItemLevel high", "SetFontSiz 40", 'Class > "Bows"', 'Class "Shield"s"'):
            self.assertTrue(messages(body, "error"), body)

    def test_good_values(self):
        for body in ("MinimapIcon -1", "PlayEffect None", "PlayEffect Red Temp", "PlayAlertSound None",
                     "DisableDropSound", "DisableDropSound True", "Sockets >= 2", 'HasExplicitMod >=1 "Merciless"'):
            self.assertEqual(messages(body), [], body)

    def test_names(self):
        self.assertIn('renamed to "Sanguar Resin"', messages('BaseType == "Crimson Copper"', "error")[0])
        self.assertIn("removed", messages('BaseType == "Bleak Crossbow"', "warning")[0])
        self.assertIn('did you mean "Exalted Orb"', messages('BaseType == "Exalted Orbb"', "error")[0])
        self.assertIn("letter case", messages('BaseType == "exalted orb"', "warning")[0])
        self.assertIn("use ==", messages('BaseType "Gold"', "warning")[0])
        self.assertIn("quote", messages("Class One Hand Swords", "warning")[0])
        self.assertTrue(messages('Class == "Shields"', "error"))

    def test_unreachable_and_unconfirmed(self):
        self.assertIn("never reached", lint("Hide\nShow\nRarity Rare")[0].message)
        self.assertIn("not confirmed", messages("DropLevel > 60")[0])


class Explain(unittest.TestCase):
    def test_first_match_wins(self):
        got = explain(SAMPLE, {"BaseType": "Exalted Orb"})
        self.assertEqual((got["result"], got["style"]["SetFontSize"]), ("Show", "45"))

    def test_continue_merges_and_last_block_decides(self):
        item = {"BaseType": "Serpentscale Boots", "Rarity": "Rare", "ItemLevel": 60}
        got = explain(SAMPLE, item)
        self.assertEqual(got["result"], "Hide")
        self.assertEqual(got["style"], {"SetBorderColor": "255 255 0", "SetFontSize": "18"})
        self.assertEqual(explain(SAMPLE, {**item, "ItemLevel": 80})["result"], "Show")

    def test_no_match_reports_default_and_assumptions(self):
        got = explain("Hide\nCorrupted True", {"BaseType": "Warbow"})
        self.assertEqual((got["result"], got["assumed"]), ("Default", ["Corrupted"]))

    def test_values_operators_and_base_data(self):
        warbow = {"BaseType": "Warbow", "HasExplicitMod": ["Merciless", "of Grief"]}
        for body, hit in (("Rarity Normal Magic", True), ("Rarity != Normal", False), ("Height 4", True),
                          ('Class != "Bows"', False), ('BaseType "War"', True), ('BaseType == "War"', False),
                          ('HasExplicitMod >=2 "Merciless" "of Grief"', True),
                          ('HasExplicitMod >=2 "Merciless"', False)):
            self.assertEqual(explain("Show\n" + body, warbow)["result"], "Show" if hit else "Default", body)

    def test_rejects_unknown_input(self):
        for item in ({"BaseType": "Nope"}, {"BaseType": "Warbow", "Colour": "Red"}):
            self.assertRaises(ValueError, explain, SAMPLE, item)


class Build(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.tmp = Path(tmp.name)
        self.source = self.tmp / "mine"
        self.source.mkdir()
        (self.source / "20-hide.filter").write_text("Hide\n", encoding="utf-8")
        (self.source / "10-show.filter").write_text('Show\nBaseType == "Exalted Orb"\n', encoding="utf-8")

    def expect(self, value):
        cases = [{"item": {"BaseType": "Exalted Orb"}, "expect": value}]
        (self.source / "expect.json").write_text(json.dumps(cases), encoding="utf-8")

    def test_builds_in_order_and_installs(self):
        self.expect("Show")
        out, _, failures = build.build(self.source, self.tmp / "dist")
        self.assertEqual(failures, [])
        text = out.read_text(encoding="utf-8")
        self.assertLess(text.index("10-show"), text.index("20-hide"))
        game = self.tmp / "game"
        game.mkdir()
        build.install(out, game)
        build.install(out, game)  # replacing our own file is fine
        (game / "mine.filter").write_text("Show\n", encoding="utf-8")
        self.assertRaises(ValueError, build.install, out, game)

    def test_failed_expectation_or_error_blocks_the_build(self):
        self.expect("Hide")
        self.assertIsNone(build.build(self.source, self.tmp / "dist")[0])
        (self.source / "expect.json").unlink()
        (self.source / "30-bad.filter").write_text("Show\nSetFontSize 99\n", encoding="utf-8")
        self.assertIsNone(build.build(self.source, self.tmp / "dist")[0])
        self.assertFalse((self.tmp / "dist").exists())


class Data(unittest.TestCase):
    def test_renames_point_to_real_items(self):
        missing = [new for new, _ in data.patches()[0].values() if new not in data.items()]
        self.assertEqual(missing, [])

    def test_meta_gems_are_skill_gems(self):
        self.assertEqual(data.items()["Projected Mirage"]["classes"], ["Skill Gems"])

    def test_quest_item_does_not_hide_the_currency(self):
        self.assertEqual(data.items()["Sanguar Resin"]["classes"][0], "Stackable Currency")

    def test_read_page(self):
        html = ('<div class="item-filter-document-body"><div class="corner-ribbon X">PoE2-only </div>'
                '<div class="item-filter-document-name">Thing </div><pre>Thing 1</pre></div>')
        self.assertEqual(refresh.read_page(html)[0], {"Thing": "PoE2-only"})


if __name__ == "__main__":
    unittest.main()
