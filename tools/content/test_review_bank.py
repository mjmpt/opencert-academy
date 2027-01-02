"""Regression tests for exported bank diagnostics and Cloud+ release QA."""

import importlib.util
import json
from pathlib import Path
import unittest

MODULE_PATH = Path(__file__).with_name("review_bank.py")
spec = importlib.util.spec_from_file_location("review_bank", MODULE_PATH)
review_bank = importlib.util.module_from_spec(spec)
spec.loader.exec_module(review_bank)


class ReviewBankTests(unittest.TestCase):
    def bank(self, count=6):
        questions = []
        for index in range(count):
            questions.append({
                "id": f"q-{index:04}",
                "d": "d1" if index < count // 2 else "d2",
                "oids": [f"o{index % 3}"],
                "a": ["b"],
                "opts": [["a", "short"], ["b", "the keyed answer is much longer than every distractor"], ["c", "other"]],
                "lang": "en",
            })
        return {
            "exam": {"id": "cloudplus", "size": 4, "domains": [
                {"id": "d1", "w": 50}, {"id": "d2", "w": 50}
            ]},
            "questions": questions,
            "projects": [{"rows": [["q-0000", "label", "wrong", "the keyed answer is much longer than every distractor", "other", "hint", "why"]]}],
            "saved": [],
        }

    def test_summarize_counts_unique_shortest_keys(self):
        summary = review_bank.summarize(self.bank())
        self.assertIn("unique_shortest_key", summary)
        self.assertEqual(summary["unique_shortest_key"], [])

    def test_cloudplus_gate_reports_active_count_and_weighted_shortages(self):
        en = review_bank.summarize(self.bank())
        ja = review_bank.summarize(self.bank())
        en["lang"] = "en"
        ja["lang"] = "ja"
        failures = review_bank.release_qa({"en": en, "ja": ja})
        self.assertTrue(any("active questions" in failure for failure in failures))
        self.assertTrue(any("weighted domain shortages" in failure for failure in failures))

    def test_export_parity_rejects_missing_locale_id(self):
        en = self.bank()
        ja = json.loads(json.dumps(en))
        ja["questions"].pop()
        failures = review_bank.check_parity(en, ja)
        self.assertTrue(any("question ID parity" in failure for failure in failures))

    def test_release_qa_limits_and_project_reuse(self):
        reports = {lang: review_bank.summarize(self.bank(180)) for lang in ("en", "ja")}
        failures = review_bank.release_qa(reports)
        self.assertTrue(any("longest-key share" in failure for failure in failures))
        self.assertTrue(any("project answer reuse" in failure for failure in failures))


if __name__ == "__main__":
    unittest.main()
