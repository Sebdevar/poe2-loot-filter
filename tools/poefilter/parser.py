"""Turns filter text into blocks. Knows the grammar, not the keywords' meaning."""
import re
from dataclasses import dataclass, field

BLOCKS = ("Show", "Hide", "Minimal")
OPERATOR = re.compile(r"\s*(>=|<=|==|!=|=|!|<|>)?")
TOKEN = re.compile(r'\s*(?:"([^"]*)"|([^\s"]+))')


@dataclass
class Value:
    text: str
    quoted: bool = False


@dataclass
class Statement:
    keyword: str
    op: str
    values: list
    line: int


@dataclass
class Block:
    kind: str
    line: int
    comment: str = ""
    statements: list = field(default_factory=list)

    @property
    def continues(self):
        return any(s.keyword == "Continue" for s in self.statements)


@dataclass
class Problem:
    line: int
    level: str  # "error" or "warning"
    message: str


def split_comment(line):
    """Split at the first # that is not inside quotes."""
    in_quotes = False
    for i, ch in enumerate(line):
        if ch == '"':
            in_quotes = not in_quotes
        elif ch == "#" and not in_quotes:
            return line[:i], line[i + 1:].strip()
    return line, ""


def parse(text):
    """Return (blocks, imports, problems)."""
    blocks, imports, problems = [], [], []
    for number, raw in enumerate(text.lstrip("\ufeff").splitlines(), 1):
        code, comment = split_comment(raw)
        if not code.strip():
            continue
        if code.count('"') % 2:
            problems.append(Problem(number, "error", "unclosed quote"))
            continue
        keyword = re.match(r"\s*([^\s\"<>=!]+)", code)
        if not keyword:
            problems.append(Problem(number, "error", f"cannot read line: {code.strip()}"))
            continue
        rest = code[keyword.end():]
        op = OPERATOR.match(rest)
        values = [Value(m[1], True) if m[1] is not None else Value(m[2])
                  for m in TOKEN.finditer(rest, op.end())]
        statement = Statement(keyword[1], op[1] or "", values, number)
        if statement.keyword in BLOCKS:
            blocks.append(Block(statement.keyword, number, comment))
            if values:
                problems.append(Problem(number, "error",
                                        f"{statement.keyword} must be alone on its line"))
        elif statement.keyword == "Import":
            imports.append(statement)
        elif blocks:
            blocks[-1].statements.append(statement)
        else:
            problems.append(Problem(number, "error",
                                    f"{statement.keyword} appears before any Show or Hide"))
    return blocks, imports, problems
