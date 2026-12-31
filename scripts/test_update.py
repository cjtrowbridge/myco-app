"""Run update failure cases without an Android SDK or network."""
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest


class UpdateTests(unittest.TestCase):
    @unittest.skipUnless(shutil.which("javac") and shutil.which("java"), "requires JDK")
    def test_diagnostics(self):
        root = Path(__file__).resolve().parents[1]
        with tempfile.TemporaryDirectory() as classes:
            subprocess.run(["javac", "-d", classes, "android/UpdateProblem.java",
                            "tests/UpdateProblemTest.java"], cwd=root, check=True)
            subprocess.run(["java", "-cp", classes, "org.ebe.host.UpdateProblemTest"], check=True)
