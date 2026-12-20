"""Build and verify a single desktop manifest across all target platforms."""

import hashlib
import json
from pathlib import Path
import sys

PLATFORMS = {"darwin_arm64": "zip", "windows_x64": "zip", "linux_x64": "AppImage"}


def build(version: str, directory: Path):
    products = {}
    checksums = []
    for platform, extension in PLATFORMS.items():
        name = f"cc-select-desktop_{version}_{platform}.{extension}"
        asset = directory / name
        if not asset.is_file() or not asset.stat().st_size:
            raise SystemExit(f"missing or empty desktop asset: {name}")
        with asset.open("rb") as stream:
            digest = hashlib.file_digest(stream, "sha256").hexdigest()
        products[platform] = {"path": name, "sha256": digest}
        checksums.append(f"{digest}  {name}\n")

    manifest = {"version": version, "products": products}
    (directory / f"cc-select-desktop_{version}_manifest.json").write_text(
        json.dumps(manifest, indent=2) + "\n", encoding="utf-8"
    )
    (directory / "SHA256SUMS").write_text("".join(checksums), encoding="utf-8")


if __name__ == "__main__":
    build(sys.argv[1], Path(sys.argv[2]))
