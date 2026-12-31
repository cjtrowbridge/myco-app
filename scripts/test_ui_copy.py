"""Keep development labels out of app copy, including native accessibility text."""
from pathlib import Path
import unittest


class InterfaceCopyTests(unittest.TestCase):
    def test_no_demo_labels(self):
        root = Path(__file__).resolve().parents[1]
        for folder, pattern in (("internal/ui", "*.go"), ("android", "*.java")):
            for path in (root / folder).glob(pattern):
                with self.subTest(source=path.name):
                    self.assertNotRegex(
                        path.read_text(encoding="utf-8"),
                        r'(?i)"[^"\n]*\b(?:sample|demo|local (?:post|profile|draft))\b[^"\n]*"',
                    )
                    self.assertNotRegex(
                        path.read_text(encoding="utf-8"),
                        r'(?i)"(?:Check unavailable|Draft storage unavailable|Refresh failed\. Tap to retry\.|Could not open drafts)"',
                    )
