#!/usr/bin/env python3
"""Reject invalid observer settings before privileged link creation.

Run under with_test_lock.py even though these CLI failures create no traffic.
"""
from pathlib import Path
import subprocess
import sys
import unittest

from netns_bench import verify_hold_reports


class HoldVerification(unittest.TestCase):
    def test_requires_every_phase_and_workload(self):
        rows = [dict(phase=phase, connections=100, errors=0)
                for phase in ('established', 'verified', 'closed')]
        rows[1]['verified'] = 100
        rows.extend(dict(mixed_workload=mode, requests=12, errors=0)
                    for mode in ('http', 'bulk'))
        verify_hold_reports(rows, 100, True)
        verify_hold_reports(rows[:3], 100, False)
        verify_hold_reports(rows + [dict(sweep_verified=100)], 100, True, True)
        for sweep in ([], [dict(sweep_verified=99)], [dict(sweep_verified=100)] * 2):
            with self.assertRaises(RuntimeError):
                verify_hold_reports(rows + sweep, 100, True, True)
        for i in range(len(rows)):
            with self.subTest(missing=i), self.assertRaises(RuntimeError):
                verify_hold_reports(rows[:i] + rows[i+1:], 100, True)
        for i, field, value in [(0, 'connections', 99), (1, 'verified', 99),
                                (2, 'errors', 1), (3, 'requests', 0), (4, 'errors', 1)]:
            changed = [row.copy() for row in rows]
            changed[i][field] = value
            with self.subTest(field=field), self.assertRaises(RuntimeError):
                verify_hold_reports(changed, 100, True)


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
