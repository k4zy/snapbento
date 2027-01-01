"""Build private release assets into a new directory from the repository root."""
import gzip
import hashlib
from pathlib import Path
import os
import re
import shutil
import subprocess
import sys
import tarfile
import tempfile
import zipfile


def package(binary, target):
    if target.suffix == ".zip":
        entry = zipfile.ZipInfo(binary.name)  # Fixed DOS epoch
        entry.create_system = 3
        entry.external_attr = 0o100755 << 16
        with zipfile.ZipFile(target, "w") as archive:
            archive.writestr(entry, binary.read_bytes(), zipfile.ZIP_DEFLATED)
    else:
        info = tarfile.TarInfo(binary.name)
        info.size = binary.stat().st_size
        info.mode = 0o755
        with target.open("wb") as raw, gzip.GzipFile(filename="", mode="wb", fileobj=raw, mtime=0) as stream:
            with tarfile.open(fileobj=stream, mode="w") as archive, binary.open("rb") as src:
                archive.addfile(info, src)


def build(version, output):
    if not re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+", version):
        sys.exit("expected vMAJOR.MINOR.PATCH")
    if version == "v0.1.0":
        sys.exit("v0.1.0 uses the original snapbento archive layout")
    output.mkdir()
    shutil.copyfile("install.sh", output / "install.sh")
    shutil.copyfile("LICENSE", output / "LICENSE")
    with tempfile.TemporaryDirectory() as tmp:
        for system in ("darwin", "linux", "windows"):
            for arch in ("amd64", "arm64"):
                windows = system == "windows"
                binary = Path(tmp) / ("bnt.exe" if windows else "bnt")
                env = dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED="0")
                subprocess.run(["go", "build", "-trimpath", "-buildvcs=false",
                                "-ldflags", f"-X main.version={version}",
                                "-o", binary, "."], env=env, check=True)
                suffix = "zip" if windows else "tar.gz"
                package(binary, output / f"snapbento_{system}_{arch}.{suffix}")
    assets = sorted(output.iterdir())
    with (output / "SHA256SUMS").open("w", encoding="ascii", newline="\n") as sums:
        for path in assets:
            print(hashlib.sha256(path.read_bytes()).hexdigest(), path.name, sep="  ", file=sums)


if __name__ == "__main__":
    build(sys.argv[1], Path(sys.argv[2]))
