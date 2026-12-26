"""Build and verify a single desktop manifest across all target platforms."""

import hashlib
import json
from pathlib import Path
import sys
import zipfile

PLATFORMS = {"darwin_arm64": "zip", "windows_x64": "zip", "linux_x64": "AppImage"}


def check_payload(asset: Path, platform: str):
    if platform == "linux_x64":
        with asset.open("rb") as stream:
            header = stream.read(11)
        if not header.startswith(b"\x7fELF") or header[8:] != b"AI\x02":
            raise SystemExit(f"invalid AppImage: {asset.name}")
        return
    try:
        with zipfile.ZipFile(asset) as archive:
            names = archive.namelist()
            if platform == "windows_x64":
                valid = names == ["CC Select.exe"]
            else:
                valid = ("CC Select.app/Contents/MacOS/CC Select" in names
                         and all(name.startswith("CC Select.app/") for name in names))
            if not valid or archive.testzip():
                raise SystemExit(f"unexpected archive contents: {asset.name}")
    except zipfile.BadZipFile as exc:
        raise SystemExit(f"invalid archive: {asset.name}") from exc


def checksum(asset: Path):
    with asset.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def build(version: str, directory: Path):
    products = {}
    checksums = []
    for platform, extension in PLATFORMS.items():
        name = f"cc-select-desktop_{version}_{platform}.{extension}"
        asset = directory / name
        if not asset.is_file() or not asset.stat().st_size:
            raise SystemExit(f"missing or empty desktop asset: {name}")
        check_payload(asset, platform)
        digest = checksum(asset)
        products[platform] = {"path": name, "sha256": digest}
        checksums.append(f"{digest}  {name}\n")

    installer = directory / f"cc-select-desktop_{version}_windows_x64-installer.exe"
    if installer.is_file():
        checksums.append(f"{checksum(installer)}  {installer.name}\n")

    manifest = {"version": version, "products": products}
    (directory / f"cc-select-desktop_{version}_manifest.json").write_text(
        json.dumps(manifest, indent=2) + "\n", encoding="utf-8"
    )
    (directory / "SHA256SUMS").write_text("".join(checksums), encoding="utf-8")


if __name__ == "__main__":
    build(sys.argv[1], Path(sys.argv[2]))
