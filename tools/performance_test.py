"""Calibrate the release checks with synthetic samples independent of host load."""
from pathlib import Path
import tempfile
import unittest

from compare import shared_tests
from performance import builds, regressions


class PerformanceTests(unittest.TestCase):
    def setUp(self):
        self.build = {builds.STOCK: [(1, 1)], builds.DRIVER: [(.4, .5)]}
        self.runtime = {i: {"stock": [(100, 32, 1)] * 10, "generated": [(99, 32, 1)] * 10}
                        for i in [*range(14), "BenchmarkSQLiteReturning"]}

    def test_build_cpu_accepts_omitted_zero_counters(self):
        actions = [{"CmdUser": 900_000_000}, {"CmdSys": 500_000_000},
                   {"CmdUser": 18_000_000, "CmdSys": 82_000_000}, {}]
        self.assertEqual(builds.compilation_cpu_seconds(actions), 1.5)

    def test_build_cpu_rejects_missing_totals(self):
        for actions in ([], [{}], [{"CmdUser": 0, "CmdSys": 0}]):
            with self.subTest(actions=actions):
                with self.assertRaisesRegex(ValueError, "No CPU time"):
                    builds.compilation_cpu_seconds(actions)

    def test_only_external_tests_are_shared(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "native_test.go").write_text("//go:build linux\n\npackage sqlite\n")
            public = root / "public_test.go"
            public.write_text("//go:build linux\n\npackage sqlite_test\n")
            self.assertEqual(list(shared_tests(root)), [public])

    def test_missing_returning_with_another_workload(self):
        self.runtime["unrelated"] = self.runtime.pop("BenchmarkSQLiteReturning")
        self.assertEqual(regressions(self.build, self.runtime), ["missing runtime workloads"])

    def test_outlier(self):
        self.runtime[0]["generated"][0] = (300, 32, 1)
        self.assertEqual(regressions(self.build, self.runtime), [])

    def test_missing_workload_and_lost_build_gain(self):
        del self.runtime[1]
        self.build[builds.DRIVER] = [(.85, .95)]
        self.assertEqual(len(regressions(self.build, self.runtime)), 3)

    def test_cpu_regression(self):
        self.runtime[0]["generated"] = [(95, 35, 1)] * 10
        self.assertEqual(len(regressions(self.build, self.runtime)), 1)

    def test_allocations_and_repeated_slowdowns(self):
        self.runtime[0]["generated"] = [(103, 32, 2)] * 10
        self.runtime[1]["generated"] = [(120, 32, 1)] * 6 + [(98, 32, 1)] * 4
        self.assertEqual(len(regressions(self.build, self.runtime)), 3)
