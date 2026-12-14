"""Check latency accounting without creating any network namespaces."""
import socket
import unittest

import paired_rtt as rtt


class PairedLatencyTests(unittest.TestCase):
    def test_quantiles_are_of_matched_differences(self):
        # Subtracting marginal p99s here would hide the single slow tunnel reply.
        result = rtt.summarize([(100, 20101), (50000, 49900), (30000, 50000)])
        self.assertEqual(result["added_us"]["p50"], 20000)
        self.assertEqual(result["added_us"]["p99"], 20001)
        self.assertEqual(result["over_20ms"], 1)

    def test_both_responses_are_checked(self):
        direct, direct_server = socket.socketpair()
        tunnel, tunnel_server = socket.socketpair()
        with direct, direct_server, tunnel, tunnel_server:
            direct_server.sendall(b"HTTP/1.1 200 OK\r\n\r\n" + rtt.BODY)
            tunnel_server.sendall(b"HTTP/1.1 500 Error\r\n\r\n" + rtt.BODY)
            with self.assertRaisesRegex(ValueError, "invalid benchmark response"):
                rtt.exchange((direct, tunnel), True)

    def test_peer_close_is_a_failure(self):
        direct, direct_server = socket.socketpair()
        tunnel, tunnel_server = socket.socketpair()
        with direct, direct_server, tunnel, tunnel_server:
            direct_server.shutdown(socket.SHUT_WR)
            with self.assertRaises(EOFError):
                rtt.exchange((direct, tunnel), False)
