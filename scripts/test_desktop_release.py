"""Offline regression tests for the desktop release aggregation job."""

import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]


class TestDesktopRelease(unittest.TestCase):
    def test_workflow(self):
        workflow = (ROOT / ".github/workflows/release.yml").read_text()
        self.assertIn("needs: desktop", workflow)
        self.assertIn("actions/download-artifact@", workflow)
        self.assertIn("scripts/desktop_release.py", workflow)
        self.assertEqual(workflow.count("gh release upload"), 1)

    def test_aggregation(self):
        with tempfile.TemporaryDirectory() as directory:
            assets = Path(directory)
            args = [sys.executable, str(ROOT / "scripts/desktop_release.py"), "0.1.4", directory]
            products = {}
            for platform, extension in [("darwin_arm64", "zip"), ("windows_x64", "zip"), ("linux_x64", "AppImage")]:
                result = subprocess.run(args, capture_output=True)
                self.assertNotEqual(result.returncode, 0)
                self.assertFalse((assets / "SHA256SUMS").exists())
                name = f"cc-select-desktop_0.1.4_{platform}.{extension}"
                content = platform.encode()
                (assets / name).write_bytes(content)
                products[platform] = {"path": name, "sha256": hashlib.sha256(content).hexdigest()}
            subprocess.run(args, check=True)
            manifest = json.loads((assets / "cc-select-desktop_0.1.4_manifest.json").read_text())
            self.assertEqual(manifest, {"version": "0.1.4", "products": products})
            self.assertCountEqual((assets / "SHA256SUMS").read_text().splitlines(),
                                  [f"{p['sha256']}  {p['path']}" for p in products.values()])


if __name__ == "__main__":
    unittest.main()
