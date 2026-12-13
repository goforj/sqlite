import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import upstream


class UpstreamTest(unittest.TestCase):
    def test_versions(self):
        self.assertFalse(upstream.changed("modernc.org/sqlite", "v1", "v1"))
        self.assertTrue(upstream.changed("github.com/glebarez/sqlite", "v1", "v2"))

    def test_engine(self):
        with tempfile.TemporaryDirectory() as tmp:
            old, new = Path(tmp) / "old", Path(tmp) / "new"
            for root in (old, new):
                root.mkdir()
                (root / "source.go").write_text("aaa")
            with patch.object(upstream, "engine", side_effect=lambda v: Path(tmp) / v):
                def differs():
                    return upstream.changed("modernc.org/sqlite", "old", "new")

                self.assertFalse(differs())
                (new / "source.go").write_text("bbb")
                self.assertTrue(differs())
                (new / "source.go").unlink()
                self.assertTrue(differs())
                self.assertTrue(upstream.changed("modernc.org/sqlite", "new", "old"))
