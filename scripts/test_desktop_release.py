"""Offline regression tests for the desktop release aggregation job."""

import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
import zipfile

sys.dont_write_bytecode = True
from desktop_release import build

ROOT = Path(__file__).resolve().parents[1]


class TestDesktopRelease(unittest.TestCase):
    def test_workflow(self):
        workflow = (ROOT / ".github/workflows/release.yml").read_text()
        self.assertIn("needs: desktop", workflow)
        self.assertIn("actions/download-artifact@", workflow)
        self.assertIn("scripts/desktop_release.py", workflow)
        self.assertEqual(workflow.count("gh release upload"), 1)

    def test_windows_payload_is_single_portable_app(self):
        workflow = (ROOT / ".github/workflows/release.yml").read_text()
        self.assertNotIn('cp "$INSTALLER" pkg/', workflow)
        self.assertIn('windows_x64-installer.exe', workflow)

    def test_invalid_archives(self):
        for platform, extra in [("windows_x64", "setup.exe"), ("darwin_arm64", "other.app/App")]:
            with self.subTest(platform=platform), tempfile.TemporaryDirectory() as directory:
                assets = Path(directory)
                for os_name in ("darwin_arm64", "windows_x64", "linux_x64"):
                    self.make_asset(assets, os_name)
                with zipfile.ZipFile(assets / f"cc-select-desktop_0.1.4_{platform}.zip", "a") as z:
                    z.writestr(extra, b"extra")
                with self.assertRaisesRegex(SystemExit, platform):
                    build("0.1.4", assets)

    def make_asset(self, assets, platform):
        base = assets / f"cc-select-desktop_0.1.4_{platform}"
        if platform == "linux_x64":
            asset = Path(f"{base}.AppImage")
            asset.write_bytes(b"\x7fELF"+bytes(4)+b"AI\x02")
        else:
            asset = Path(f"{base}.zip")
            with zipfile.ZipFile(asset, "w") as z:
                name = "CC Select.exe" if platform == "windows_x64" else "CC Select.app/Contents/MacOS/CC Select"
                z.writestr(name, b"desktop")
        return asset

    def test_installer_is_checked_but_not_selected(self):
        with tempfile.TemporaryDirectory() as directory:
            assets = Path(directory)
            for platform in ("darwin_arm64", "windows_x64", "linux_x64"):
                self.make_asset(assets, platform)
            setup = assets / "cc-select-desktop_0.1.4_windows_x64-installer.exe"
            setup.write_bytes(b"setup")
            build("0.1.4", assets)
            self.assertIn(setup.name, (assets / "SHA256SUMS").read_text())
            self.assertNotIn(setup.name, (assets / "cc-select-desktop_0.1.4_manifest.json").read_text())
            self.make_asset(assets, "linux_x64").write_bytes(b"invalid")
            with self.assertRaisesRegex(SystemExit, "invalid AppImage"):
                build("0.1.4", assets)

    def test_linux_gui_name_is_distinct(self):
        task = (ROOT / "desktop/build/linux/Taskfile.yml").read_text()
        self.assertIn('-binary "cc-select-desktop"', task)
        self.assertIn("EXEC: 'cc-select-desktop'", task)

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
                content = self.make_asset(assets, platform).read_bytes()
                products[platform] = {"path": name, "sha256": hashlib.sha256(content).hexdigest()}
            subprocess.run(args, check=True)
            manifest = json.loads((assets / "cc-select-desktop_0.1.4_manifest.json").read_text())
            self.assertEqual(manifest, {"version": "0.1.4", "products": products})
            self.assertCountEqual((assets / "SHA256SUMS").read_text().splitlines(),
                                  [f"{p['sha256']}  {p['path']}" for p in products.values()])


if __name__ == "__main__":
    unittest.main()
