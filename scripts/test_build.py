"""Build outcome and stale artifact regressions; no compiler required."""
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
import contextlib
import io
from unittest.mock import patch

import build
import run_artifact


class BuildOutcomeTests(unittest.TestCase):
    def setUp(self):
        # Driver errors here are intentional. Keep normal build output readable.
        for redirect in (contextlib.redirect_stdout, contextlib.redirect_stderr):
            capture = redirect(io.StringIO())
            capture.__enter__()
            self.addCleanup(capture.__exit__, None, None, None)

    def run_driver(self, matrix, args):
        with (patch.object(sys, "argv", ["build.py", *args]),
              patch.object(build, "build_target_matrix", return_value=matrix),
              patch.object(build, "_print_feasibility_report"),
              patch.object(build, "_run_build"),
              patch.object(build, "run_checks", return_value=True),
              patch.object(build, "_persist_report")):
            return build.main()

    def test_no_feasible_targets(self):
        for args in ([], ["--verify"]):
            self.assertEqual(self.run_driver([], args), 1)

    def test_attempted_failure_with_previous_artifact(self):
        with tempfile.TemporaryDirectory() as tmp:
            old = Path(tmp)/"latest"
            old.write_bytes(b"\x00asm\x01\x00\x00\x00")
            good = build.Target("js", "wasm", "web", ".wasm", "latest.wasm", output_path=old, build_ok=True)
            failed = build.Target("linux", "amd64", "linux", "", "latest", output_path=old)
            for args in ([], ["--verify"]):
                self.assertEqual(self.run_driver([good, failed], args), 1)

    def test_failed_fresh_build_never_runs_existing_binary(self):
        target = build.Target("linux", "amd64", "linux", "", "latest")
        with (patch.object(sys, "argv", ["run_artifact.py", "--fresh"]),
              patch.object(run_artifact, "_host_key", return_value=("linux", "amd64")),
              patch.object(build, "build_target_matrix", return_value=[target]),
              patch.object(run_artifact.subprocess, "run", return_value=subprocess.CompletedProcess([], 1)) as run):
            self.assertEqual(run_artifact.main(), 1)
            self.assertEqual(run.call_count, 1)
            self.assertEqual(Path(run.call_args.args[0][1]).name, "build.py")

    def test_gate_stops_compilation(self):
        target = build.Target("linux", "amd64", "linux", "", "latest")
        for checks in ([], [[]], [["tests"]], [["tests"], ["vet"]]):
            with (self.subTest(checks=checks),
                patch.object(sys, "argv", ["build.py"]),
                patch.object(build, "build_target_matrix", return_value=[target]),
                patch.object(build, "_print_feasibility_report"),
                patch.object(build, "product_checks", return_value=checks),
                patch.object(build.subprocess, "run", side_effect=[None]*(len(checks)-1)+[subprocess.CalledProcessError(1, "check")]),
                patch.object(build, "_persist_report"),
                patch.object(build, "_run_build") as compile_target
            ):
                self.assertEqual(build.main(), 1)
                compile_target.assert_not_called()


class AndroidVersionTests(unittest.TestCase):
    def test_build_codes_advance_even_with_clock_skew(self):
        epoch = 1735689600
        code = build.android_debug.build_code(1, epoch + 100)
        self.assertEqual(code, 100)
        self.assertEqual(build.android_debug.build_code(code, epoch + 100), 101)
        self.assertEqual(build.android_debug.build_code(code, epoch + 50), 101)
