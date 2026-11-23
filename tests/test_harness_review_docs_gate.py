"""Spec: docs/specs/task-retrospective.md — docs-only gate and visible supervisor close."""
from html.parser import HTMLParser
import json
from pathlib import Path
import unittest


ROOT = Path(__file__).resolve().parents[1]
SKILL = ROOT / "skills/harness-review/SKILL.md"
SPEC = ROOT / "docs/specs/task-retrospective.md"
GUIDE = ROOT / ".artifacts-manager/harness-review-guide.html"
OVERVIEW = ROOT / ".artifacts-manager/agent-fabric-architecture-lifecycle.html"
MANIFEST = ROOT / ".artifacts-manager/manifest.json"
AUDIT = ROOT / "skills/harness-review/scripts/audit.py"

PHRASES = (
    "delegate-task",
    "permission-only Execution preflight",
    "canonical prose and guidance",
    "mechanical docs/artifact mirrors",
    "no new approval inside existing authority",
    "explicit path allowlist",
    "runtime/config, permissions, and mixed changes",
    "Do not change credentials, models, or permissions.",
    "## findings",
    "## proposed improvements/fixes",
    "only after verified applicable delivery",
    "next step:",
    "reason:",
    "clears:",
    "owner:",
    "justified no-change",
    "not the source launch, child returns, or JSONL",
    "audit record stay unchanged",
)


def close_defects(text, delivered):
    # Spec: docs/specs/task-retrospective.md — visible close only; not audit schema.
    defects = []
    lines = text.splitlines()
    if lines.count("## findings") != 1 or lines.count("## proposed improvements/fixes") != 1:
        return ["headings"]
    findings_at = lines.index("## findings")
    improvements_at = lines.index("## proposed improvements/fixes")
    if findings_at > improvements_at:
        defects.append("order")
    findings = [line[2:].strip() for line in lines[findings_at + 1:improvements_at] if line.startswith("- ")]
    improvements = [line[2:].strip() for line in lines[improvements_at + 1:] if line.startswith("- ")]

    def ident(item):
        return item.split(":", 1)[0].strip() if ":" in item else ""

    finding_ids = {ident(item) for item in findings}
    improvement_ids = {ident(item) for item in improvements}
    if not finding_ids or finding_ids != improvement_ids or "" in finding_ids:
        defects.append("mapping")
    for fid in finding_ids:
        blob = " ".join(item for item in findings + improvements if ident(item) == fid)
        statuses = [status for status in ("fixed", "pending", "blocked") if f"`{status}`" in blob]
        no_change = "no-change" in blob
        if no_change and statuses:
            defects.append(f"{fid}:false-status")
        if "fixed" in statuses and fid not in delivered:
            defects.append(f"{fid}:fixed-without-delivery")
        if "pending" in statuses and "next step:" not in blob:
            defects.append(f"{fid}:pending")
        if "blocked" in statuses and any(label not in blob for label in ("reason:", "clears:", "owner:")):
            defects.append(f"{fid}:blocked")
        if not statuses and not no_change:
            defects.append(f"{fid}:unclassified")
    return defects


class _BalancedHTML(HTMLParser):
    def __init__(self):
        super().__init__()
        self.stack = []
        self.void = {"meta", "br", "img", "link", "input"}

    def handle_starttag(self, tag, attrs):
        if tag not in self.void:
            self.stack.append(tag)

    def handle_endtag(self, tag):
        if tag in self.void:
            return
        if not self.stack or self.stack[-1] != tag:
            raise ValueError(f"unexpected </{tag}>")
        self.stack.pop()


class DocsOnlyGateTests(unittest.TestCase):
    def test_owners_and_mirrors_state_the_gate_and_close(self):
        # Spec: docs/specs/task-retrospective.md
        for path in (SKILL, SPEC, GUIDE, OVERVIEW):
            text = " ".join(path.read_text().split())
            for phrase in PHRASES:
                self.assertIn(phrase, text, f"{path.name} missing {phrase}")
        manifest = json.loads(MANIFEST.read_text())
        by_id = {item["id"]: item for item in manifest["artifacts"]}
        self.assertEqual(by_id["harness-review-guide"]["file"], "harness-review-guide.html")
        self.assertEqual(by_id["agent-fabric-architecture-lifecycle"]["file"],
                         "agent-fabric-architecture-lifecycle.html")
        self.assertTrue(all(item["updatedAt"].startswith("2026-11-23") for item in by_id.values()))
        self.assertIn("permission-only Execution preflight", (ROOT / "CHANGELOG.md").read_text())
        for path in (GUIDE, OVERVIEW):
            parser = _BalancedHTML()
            parser.feed(path.read_text())
            self.assertEqual(parser.stack, [], path.name)
        audit = AUDIT.read_text()
        self.assertNotIn("## findings", audit)
        self.assertNotIn("permission-only Execution preflight", audit)
        self.assertIn("'correction_started'", audit)

    def test_positive_close_accepts_delivered_fixed_and_plain_no_change(self):
        text = "\n".join((
            "## findings",
            "- F1: permission preflight blocked a docs-only correction.",
            "- F2: the runbook already named the flag.",
            "## proposed improvements/fixes",
            "- F1: `fixed` after verified applicable delivery.",
            "- F2: justified no-change.",
        ))
        self.assertEqual(close_defects(text, {"F1"}), [])

    def test_positive_close_accepts_pending_and_blocked_with_required_facts(self):
        text = "\n".join((
            "## findings",
            "- P1: managed install is not verified.",
            "- B1: audit history disagrees on directory.",
            "## proposed improvements/fixes",
            "- P1: `pending` next step: supervisor verifies the managed install.",
            "- B1: `blocked` reason: directory split. clears: audit owner reconciles history. owner: supervisor.",
        ))
        self.assertEqual(close_defects(text, set()), [])

    def test_negative_close_rejects_false_status_and_non_supervisor_surfaces(self):
        missing = "Launch message without the supervisor headings."
        self.assertIn("headings", close_defects(missing, set()))
        child = '{"event":"correction_completed","findings":[]}'
        self.assertIn("headings", close_defects(child, set()))
        false_fixed = "\n".join((
            "## findings",
            "- F1: guidance was already correct.",
            "## proposed improvements/fixes",
            "- F1: justified no-change, also `fixed`.",
        ))
        self.assertIn("F1:false-status", close_defects(false_fixed, {"F1"}))
        undelivered = "\n".join((
            "## findings",
            "- F1: docs gate not delivered.",
            "## proposed improvements/fixes",
            "- F1: `fixed`.",
        ))
        self.assertIn("F1:fixed-without-delivery", close_defects(undelivered, set()))
        pending = "\n".join((
            "## findings",
            "- P1: install remains.",
            "## proposed improvements/fixes",
            "- P1: `pending`.",
        ))
        self.assertIn("P1:pending", close_defects(pending, set()))
        blocked = "\n".join((
            "## findings",
            "- B1: recorder rejected the start.",
            "## proposed improvements/fixes",
            "- B1: `blocked` reason: directory split.",
        ))
        self.assertIn("B1:blocked", close_defects(blocked, set()))
        unmapped = "\n".join((
            "## findings",
            "- F1: one finding.",
            "## proposed improvements/fixes",
            "- F2: `pending` next step: map the finding.",
        ))
        self.assertIn("mapping", close_defects(unmapped, set()))


if __name__ == "__main__":
    unittest.main()
