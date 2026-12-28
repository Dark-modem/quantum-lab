import copy
import json
import unittest
from pathlib import Path

from validate_lab_plan import validate

PLAN = json.loads((Path(__file__).parent / "lab-test-plan.v1.json").read_text())


class ValidateLabPlan(unittest.TestCase):
    def test_valid(self):
        self.assertEqual(validate(PLAN), [])

    def test_covers_14_cores(self):
        self.assertEqual(len(PLAN["cores"]), 14)

    def test_missing_core_rejected(self):
        bad = copy.deepcopy(PLAN)
        bad["cores"] = bad["cores"][:-1]
        self.assertTrue(validate(bad))

    def test_missing_evidence_rejected(self):
        bad = copy.deepcopy(PLAN)
        bad["cores"][0]["scenarios"][0]["evidence"] = []
        self.assertTrue(validate(bad))

    def test_every_core_has_verify_scenarios(self):
        for core in PLAN["cores"]:
            self.assertTrue(any("-verify-" in s["id"] for s in core["scenarios"]))


if __name__ == "__main__":
    unittest.main()
