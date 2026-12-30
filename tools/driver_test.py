"""Reject driver source drift before generating any platform variants."""
import os
import unittest
from unittest.mock import patch

with patch("os.chdir"), patch.dict(os.environ):
    from generate.build import reduce_driver_allocations


class DriverTests(unittest.TestCase):
    def test_changed_source(self):
        text = "\tb := make([]byte, len)\n\tcopy(b, (*libc.RawMem)(unsafe.Pointer(p))[:len:len])\n\treturn string(b), nil"
        for count in (0, 2):
            with self.subTest(count=count):
                with self.assertRaisesRegex(ValueError, "Review driver change near.*make"):
                    reduce_driver_allocations(text * count)
