"""Check Myco's governing Markdown, requirement map and milestone graph.

Only the host documents use this convention. No submodules, network or
Markdown dependencies are needed. Run with unittest discovery from the root.
"""
from collections import Counter
from pathlib import Path
import posixpath
import re
import unittest

ROOT = Path(__file__).resolve().parents[1]
CONTRACT = "docs/REQUIREMENTS.md"
METHODS = "docs/TESTING.md"
LEVELS = {
    "README.md": 0, "AGENTS.md": 1, "ROADMAP.md": 2, "PRIOR_ART.md": 3,
    "docs/ENGINEERING.md": 3, "docs/ARCHITECTURE.md": 3,
    "docs/ACCESSIBILITY.md": 3, "docs/INTERFACE.md": 3,
    CONTRACT: 3, METHODS: 4,
}
LINK = re.compile(r"\[([^\]\n]+)\]\(([^)\n]+)\)")
ID = re.compile(r"\b[A-Z][A-Z0-9]*-\d{3}\b")


def prose(path):
    text = (ROOT / path).read_text(encoding="utf-8")
    return re.sub(r"^~~~.*?^~~~|^`{3}.*?^`{3}|`[^`\n]+`", "", text, flags=re.M | re.S)


def heading(title):
    return re.sub(r"[^\w -]", "", title.lower()).replace(" ", "-")


def require(ok, detail):
    if not ok:
        raise ValueError(detail)


def check_links(files):
    edges = {name: set() for name in files}
    for name, text in files.items():
        for _, href in LINK.findall(text):
            if href.startswith(("https://", "http://")):
                continue
            path, _, anchor = href.partition("#")
            dest = posixpath.normpath(posixpath.join(posixpath.dirname(name), path)) if path else name
            target = ROOT / dest
            require(not posixpath.isabs(path) and target.is_relative_to(ROOT)
                    and ".." not in target.parts
                    and dest.split("/")[0] not in ("libmyco", "third_party", "agentic-pipelines")
                    and target.is_file(), f"{name}: unavailable local target {href}")
            if dest in files and dest != name:
                require(LEVELS[dest] > LEVELS[name], f"{name}: upward or peer link {href}")
                edges[name].add(dest)
            if anchor:
                body = files[dest] if dest in files else prose(dest)
                titles = re.findall(r"^#+ (.+)$", body, re.M)
                require(sum(heading(h) == anchor for h in titles) == 1, f"{name}: invalid anchor {href}")
    # Strictly descending authority already excludes cycles.
    reached = {"README.md"}
    for name in sorted(files, key=LEVELS.get):
        if name in reached:
            reached.update(edges[name])
    require(reached == files.keys(), f"orphaned documents: {files.keys() - reached}")


def check_mapping(contract, roadmap):
    owners = {}
    section = ""
    for line in contract.splitlines():
        if line.startswith("## "):
            section = heading(line[3:])
        if not line.startswith("| ") or line.startswith(("| ID |", "| ---")):
            continue
        key, kind, outcome, method = [c.strip() for c in line.strip("|").split("|")]
        require(section and ID.fullmatch(key) and key not in owners, f"invalid or duplicate ID {key}")
        require(kind in {"Core", "Target", "Conditional", "Research"} and outcome, f"empty contract {key}")
        link = LINK.fullmatch(method)
        require(link and link[2].startswith("TESTING.md#") and link[2][-1] != "#", f"missing test for {key}")
        owners[key] = section

    needs = {}
    for key, deps in re.findall(r"^\| (A\d+) \| [^|]+ \| ([^|]+) \|", roadmap, re.M):
        require(key not in needs, f"duplicate milestone {key}")
        needs[key] = set() if deps == "—" else set(deps.split(", "))
    rows = re.findall(r"^- \*\*(A\d+)\*\* (.+)$", roadmap, re.M)
    require(needs and Counter(k for k, _ in rows) == Counter(needs.keys()), "milestone map mismatch")
    for deps in needs.values():
        require(deps <= needs.keys(), f"unknown prerequisites {deps - needs.keys()}")
    while needs:
        ready = {key for key, deps in needs.items() if not deps.intersection(needs)}
        require(ready, f"milestone cycle involving {list(needs)}")
        for key in ready:
            del needs[key]

    mapped = []
    for milestone, line in rows:
        previous = len(mapped)
        for label, href in LINK.findall(line):
            for key in ID.findall(label):
                require(key in owners and href == f"{CONTRACT}#{owners[key]}", f"{milestone}: wrong section for {key}")
                mapped.append(key)
        require(len(mapped) > previous, f"{milestone}: missing requirements")
    counts = Counter(mapped)
    require(owners and counts == Counter(owners.keys()),
            f"missing or repeated mappings: {[k for k in owners if counts[k] != 1]}")


class DocumentationTests(unittest.TestCase):
    def test_links_and_reachability(self):
        check_links({name: prose(name) for name in LEVELS})

    def test_acceptance_map(self):
        check_mapping(prose(CONTRACT), prose("ROADMAP.md"))

    def test_rejected_links(self):
        files = {name: "" for name in LEVELS}
        files["README.md"] = "\n".join(f"[read]({name})" for name in files)
        check_links(files)
        for href in ("#missing", "../README.md", "../third_party/missing.md", "../no-file.md"):
            with self.subTest(href=href), self.assertRaises(ValueError):
                check_links({**files, METHODS: f"[bad]({href})"})
        with self.assertRaisesRegex(ValueError, "orphaned"):
            check_links({**files, "README.md": ""})

    def test_rejected_mappings(self):
        contract = "## Example\n| EX-001 | Core | Observable | [Check](TESTING.md#example) |"
        road = "| A01 | Example | — | None |\n- **A01** [EX-001](docs/REQUIREMENTS.md#example)"
        check_mapping(contract, road)
        for bad in (road.replace("—", "A01"), road.replace("EX-001", ""),
                    road.replace("EX-001", "EX-001, EX-001"),
                    road.replace("—", "A02"), road.replace("#example", "#wrong")):
            with self.subTest(road=bad), self.assertRaises(ValueError):
                check_mapping(contract, bad)
        with self.assertRaisesRegex(ValueError, "duplicate ID"):
            check_mapping(contract + "\n" + contract, road)
        with self.assertRaisesRegex(ValueError, "missing test"):
            check_mapping(contract.replace("[Check](TESTING.md#example)", "pending"), road)
