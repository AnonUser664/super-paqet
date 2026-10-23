"""Check explicit production SA/SA validation without weakening legacy S/PA checks."""
import pathlib
import struct
import tempfile
import unittest
from check_migration_wire import check


def frame(source, destination, flags, counter=1):
    """Encode the fixed envelope independently of the validator under test."""
    seed = 100000
    stamp = seed + (counter >> 3)
    if flags in (2, 18):
        sequence = 1 + (counter & 7)
        ack = sequence + 1 if flags == 18 else 0
        options = bytes([2, 4, 5, 180, 4, 2, 8, 10]) + struct.pack('!II', stamp, 0) + bytes([1, 3, 3, 8])
    else:
        sequence = seed + (counter << 7)
        ack = sequence - (counter & 1023) + 1400
        options = bytes([1, 1, 8, 10]) + struct.pack('!II', stamp, stamp - (counter % 200 + 50))
    tcp = struct.pack('!HHIIBBHHH', source, destination, sequence, ack,
                      ((20 + len(options)) // 4) << 4, flags, 65535, 0, 0) + options + b'test'
    ip = struct.pack('!BBHHHBBHII', 0x45, 184, 20 + len(tcp), 0, 0x4000, 64, 6, 0, 1, 2)
    return bytes(12) + b'\x08\x00' + ip + tcp


class MigrationWireProfiles(unittest.TestCase):
    """Validate both flag profiles and reject selecting the wrong one."""

    def capture(self, directory, flags):
        """Keep a new Ethernet pcap for each case, including fresh client sources."""
        data = struct.pack('<IHHIIII', 0xa1b2c3d4, 2, 4, 0, 0, 65535, 1)
        for packet in [frame(40000, 29999, flags[0]), frame(29999, 40000, flags[1]),
                       frame(40001, 29999, flags[0]), frame(29999, 40001, flags[1], 2)]:
            data += struct.pack('<IIII', 0, 0, len(packet), len(packet)) + packet
        path = pathlib.Path(directory) / 'wire.pcap'
        path.write_bytes(data)
        return path

    def test_sa_profile_checks_ack_and_fresh_source(self):
        """Current SA/SA captures must satisfy the retained SYN encoder branch."""
        with tempfile.TemporaryDirectory() as directory:
            result = check(self.capture(directory, (18, 18)), 'SA', 'SA')
            self.assertEqual(len(result['sources']), 2)
            self.assertEqual(result['packets']['return_SA'], 2)
            self.assertIsNone(result['backend_seed_retained'])

    def test_legacy_profile_stays_strict(self):
        """The default still checks S/PA and its ordinary-return encoder seed."""
        with tempfile.TemporaryDirectory() as directory:
            self.assertTrue(check(self.capture(directory, (2, 24)))['backend_seed_retained'])
            with self.assertRaises(AssertionError):
                check(self.capture(directory, (18, 18)))
