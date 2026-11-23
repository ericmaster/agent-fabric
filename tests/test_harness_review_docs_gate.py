"""Spec: docs/specs/task-retrospective.md — docs-only gate and visible supervisor close."""
import json
from pathlib import Path
import unittest


ROOT = Path(__file__).resolve().parents[1]
SKILL = ROOT / "skills/harness-review/SKILL.md"
SPEC = ROOT / "docs/specs/task-retrospective.md"
GUIDE = ROOT / ".artifacts-manager/harness-review-guide.html"
OVERVIEW = ROOT / ".artifacts-manager/agent-fabric-architecture-lifecycle.html"
MANIFEST = ROOT / ".artifacts-manager/manifest.json"

# Spec: docs/specs/task-retrospective.md — short bounds, not a second policy.
GATE = ("docs-only", "authorized", "path allowlist", "isolated worktree",
        "independent patch review", "mixed changes", "preflight")
CLOSE = ("## findings", "## proposed improvements/fixes", "verified applicable delivery",
         "reason:", "clears:", "owner:")
FIXED_CLAUSE = "`fixed` only after verified applicable delivery"
PENDING_CLAUSE = "`pending` with `next step:`"


def between(text, start, end):
    # Spec: docs/specs/task-retrospective.md via DocsOnlyGateTests
    if start not in text:
        raise AssertionError(f"missing start {start!r}")
    body = text.split(start, 1)[1]
    if end not in body:
        raise AssertionError(f"missing end {end!r}")
    return start + body.split(end, 1)[0]


def normalized(section):
    # Spec: docs/specs/task-retrospective.md via DocsOnlyGateTests
    return " ".join(section.split())


def missing(section, required):
    # Spec: docs/specs/task-retrospective.md via DocsOnlyGateTests
    text = normalized(section)
    return [token for token in required if token not in text]


def close_clause_gaps(section):
    # Spec: docs/specs/task-retrospective.md via DocsOnlyGateTests
    text = normalized(section)
    return [name for name, clause in (("fixed", FIXED_CLAUSE), ("pending", PENDING_CLAUSE))
            if clause not in text]


class DocsOnlyGateTests(unittest.TestCase):
    # Spec: docs/specs/task-retrospective.md

    def setUp(self):
        self.skill = SKILL.read_text()
        self.spec = SPEC.read_text()
        self.skill_gate = between(self.skill, "## 4. Correct selected findings", "## 5. Append")
        self.spec_gate = between(self.spec, "A bounded authorized docs-only change",
                                 "Installed/generated copies are delivery targets")
        self.skill_close = between(self.skill, "## 3. Decide within the selected scope",
                                   "## 4. Correct selected findings")
        self.spec_close = between(self.spec, "The final", "Reviewer and source differ")

    def test_gate_sections_keep_docs_only_exception_and_non_doc_preflight(self):
        for section in (self.skill_gate, self.spec_gate):
            self.assertEqual(missing(section, GATE), [])
            self.assertIn("permission-only", section)

    def test_close_sections_require_headings_delivery_and_blocked_details(self):
        for section in (self.skill_close, self.spec_close):
            self.assertEqual(missing(section, CLOSE), [])
            self.assertIn("source launch", section)
            self.assertIn("JSONL", section)

    def test_close_clauses_bind_fixed_after_delivery_and_pending_to_next_step(self):
        # In-memory mutations of the extracted canonical close, not a fake message.
        for section in (self.skill_close, self.spec_close):
            source = normalized(section)
            self.assertEqual(close_clause_gaps(source), [])
            self.assertIn(FIXED_CLAUSE, source)
            swapped = source.replace("only after", "only before", 1)
            self.assertIn("fixed", close_clause_gaps(swapped))
            self.assertNotIn("pending", close_clause_gaps(swapped))
            missing_step = source.replace("`next step:`", "", 1)
            self.assertIn("pending", close_clause_gaps(missing_step))
            self.assertNotIn("fixed", close_clause_gaps(missing_step))

    def test_removing_a_canonical_gate_or_close_token_fails(self):
        # In-memory only: mutate the extracted canonical section, not a fake message.
        for section, required in ((self.skill_gate, GATE), (self.spec_gate, GATE),
                                  (self.skill_close, CLOSE), (self.spec_close, CLOSE)):
            source = normalized(section)
            for token in required:
                self.assertIn(token, source)
                mutated = source.replace(token, "")
                self.assertNotEqual(mutated, source)
                self.assertIn(token, missing(mutated, required))

    def test_manifest_and_direct_links_name_existing_workflow_files(self):
        files = {item["id"]: item["file"] for item in json.loads(MANIFEST.read_text())["artifacts"]}
        self.assertEqual(files["harness-review-guide"], "harness-review-guide.html")
        self.assertEqual(files["agent-fabric-architecture-lifecycle"],
                         "agent-fabric-architecture-lifecycle.html")
        for name in files.values():
            self.assertTrue((ROOT / ".artifacts-manager" / name).is_file(), name)
        self.assertIn("artifact/harness-review-guide", OVERVIEW.read_text())
        guide = GUIDE.read_text()
        self.assertIn("skills/harness-review/SKILL.md", guide)
        self.assertIn("docs/specs/task-retrospective.md", guide)


if __name__ == "__main__":
    unittest.main()
