#!/usr/bin/env python3
"""Reject invalid observer settings before privileged link creation.

Run under with_test_lock.py even though these CLI failures create no traffic.
"""
from pathlib import Path
import subprocess
import sys
import unittest


class MetricsObserverPreflight(unittest.TestCase):
    """A malformed diagnostic cadence must not create an uncontrolled observer."""

    def test_invalid_intervals_fail_preflight(self):
        """Nonfinite, negative and out-of-range cadences fail before root checks."""
        script = Path(__file__).with_name('netns_bench.py')
        for value in ('nan', 'inf', '-1', '0.5', '61'):
            with self.subTest(interval=value):
                result = subprocess.run(
                    [sys.executable, '-B', str(script), '--metrics-interval', value],
                    capture_output=True, text=True, timeout=5)
                self.assertEqual(result.returncode, 2)
                self.assertIn('metrics-interval must be', result.stderr)

    def test_legacy_observer_fails_preflight(self):
        """Upstream fixtures lack the enterprise metrics endpoint."""
        result = subprocess.run(
            [sys.executable, '-B', str(Path(__file__).with_name('netns_bench.py')),
             '--legacy', '--metrics-interval', '5'],
            capture_output=True, text=True, timeout=5)
        self.assertEqual(result.returncode, 2)
        self.assertIn('metrics timeline requires enterprise', result.stderr)


class PairedRTTPreflight(unittest.TestCase):
    def test_bulk_pause_requires_a_mixed_hold(self):
        script = Path(__file__).with_name("netns_bench.py")
        for options in (["-1"], ["1"], ["1", "--mixed"], ["1", "--hold", "100"]):
            with self.subTest(options=options):
                result = subprocess.run([sys.executable, "-B", str(script), "--mixed-bulk-gap-ms", *options],
                                        capture_output=True, text=True, timeout=5)
                self.assertEqual(result.returncode, 2)
                self.assertIn("mixed-bulk-gap-ms", result.stderr)

    def test_rejects_unsupported_probe_combinations(self):
        script = Path(__file__).with_name("netns_bench.py")
        for options in (["-1"], ["33"], ["4", "--duration", "4"], ["4", "--legacy"],
                        ["4", "--ipv6"], ["4", "--iperf"], ["4", "--http-warmup", "1"]):
            with self.subTest(options=options):
                result = subprocess.run([sys.executable, "-B", str(script), "--rtt-pairs", *options],
                                        capture_output=True, text=True, timeout=5)
                self.assertEqual(result.returncode, 2)
                self.assertIn("rtt-pairs", result.stderr)


class RecoveryThresholdPreflight(unittest.TestCase):
    """Match recovery-duration validation before any privileged fixture starts."""

    def test_invalid_stall_threshold_fails_before_namespace_creation(self):
        for value in ('0', '9', '601'):
            with self.subTest(seconds=value):
                result = subprocess.run(
                    [sys.executable, '-B', str(Path(__file__).with_name('netns_bench.py')),
                     '--stall-seconds', value],
                    capture_output=True, text=True, timeout=5)
                self.assertEqual(result.returncode, 2)
                self.assertIn('stall-seconds must be 10..600', result.stderr)


if __name__ == '__main__':
    unittest.main()
