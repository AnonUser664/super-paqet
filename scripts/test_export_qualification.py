"""Verify that exported acceptance preserves benchmark failure evidence."""
import unittest

from export_qualification import workloads


class WorkloadAcceptance(unittest.TestCase):
    def test_rejects_warmup_failure_even_if_measured_requests_pass(self):
        with self.assertRaises(ValueError):
            workloads([{"requests": 10, "errors": 0, "warmup_errors": 1}])

    def test_accepts_older_success_record_without_warmup_fields(self):
        rows = [{"requests": 10, "errors": 0}]
        self.assertEqual(workloads(rows), rows)
