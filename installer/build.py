"""Build offline desktop and application archives from an immutable Git tree."""

import hashlib
import io
import os
import posixpath
import re
import subprocess
import tempfile
from pathlib import Path
from urllib.parse import unquote
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

ROOT = Path(__file__).resolve().parents[1]
DIST = ROOT / "dist"


def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def write(z, name, data):
    info = ZipInfo(name)
    info.create_system = 3
    info.external_attr = (
        0o100755
        if name.endswith((".sh", ".exe")) or name.startswith("bin/")
        else 0o100644
    ) << 16
    z.writestr(info, data, compress_type=ZIP_DEFLATED)


def include(path, part):
    if path.startswith((".github/", ".agents/", "tests/", "tools/", "installer/")):
        return False
    if path in {"AGENTS.md", "CLAUDE.md", "Makefile", "CONTRIBUTING.md"}:
        return False
    if path.startswith("ops/"):
        return path.startswith("ops/security-and-releases.")
    if path.startswith("apps/vesktop/profile/"):
        raise ValueError("private profile found in Git")
    if path.startswith("apps/"):
        return part == "apps"
    if path in {
        "LICENSE",
        "setup.sh",
        "Setup.cmd",
        "Setup.ps1",
        "CREDITS.md",
        "README.md",
        "README.ru.md",
        "terminal/appearance.json",
    }:
        return True
    if path.startswith(("wallpaper/", "screenshots/")):
        return False
    return part == "desktop"


def guide_links(bundle, revision, windows):
    """Keep local links when possible, and point missing assets to this revision."""
    repo = "moonstice-windots" if windows else "solstice-dots"
    base = f"https://github.com/shadedfern/{repo}/blob/{revision}/"

    def link(match):
        url = match[1]
        if url.startswith("#") or "://" in url:
            return match[0]
        dest = posixpath.normpath(posixpath.join(posixpath.dirname(doc), url))
        path = unquote(dest.split("#")[0])
        if path in bundle or any(item.startswith(path + "/") for item in bundle):
            return match[0]
        return "](" + base + dest + ")"

    for doc in (
        "docs/guide.md",
        "DESKTOP.md",
        "DESKTOP.ru.md",
        "installer/README.ru.md",
        "ops/security-and-releases.md",
        "ops/security-and-releases.ru.md",
        "README.md",
        "README.ru.md",
        "CREDITS.md",
        "installer/README.md",
    ):
        if doc in bundle:
            bundle[doc] = re.sub(r"\]\(([^)]+)\)", link, bundle[doc].decode()).encode()


def build():
    if git("status", "--porcelain"):
        raise SystemExit("Build in a clean checkout")
    revision = git("rev-parse", "HEAD").decode().strip()
    windows = (ROOT / "Setup.ps1").is_file()
    name, system = ("moonstice", "windows") if windows else ("solstice", "linux")
    DIST.mkdir(exist_ok=True)
    sums = []
    with tempfile.TemporaryDirectory() as work:
        source = ZipFile(io.BytesIO(git("archive", "--format=zip", revision)))
        files = {
            f.filename: source.read(f) for f in source.infolist() if not f.is_dir()
        }
        for path, data in files.items():
            if path.startswith("installer/") and path.endswith((".go", "go.mod")):
                (Path(work) / Path(path).name).write_bytes(data)
        bins = {}
        for arch in ("amd64", "arm64"):
            binary = "setup-" + arch + (".exe" if windows else "")
            subprocess.run(
                [
                    "go",
                    "build",
                    "-trimpath",
                    "-buildvcs=false",
                    "-ldflags",
                    f"-s -w -X main.version={revision}",
                    "-o",
                    binary,
                    ".",
                ],
                cwd=work,
                check=True,
                env=dict(
                    os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED="0", GOWORK="off"
                ),
            )
            bins["bin/" + binary] = (Path(work) / binary).read_bytes()
        for part in ("apps", "desktop"):
            target = DIST / f"{name}-{part}.zip"
            bundle = {p: b for p, b in files.items() if include(p, part)}
            bundle.update(bins)
            for guide in ("installer/README.md", "installer/README.ru.md"):
                bundle[guide] = files[guide]
            bundle["REVISION"] = (revision + "\n").encode()
            guide_links(bundle, revision, windows)
            with ZipFile(target, "w") as archive:
                for path, data in sorted(bundle.items()):
                    write(archive, path, data)
                hashes = "".join(
                    f"{sha(data)}  {path}\n" for path, data in sorted(bundle.items())
                )
                write(archive, "SHA256SUMS", hashes.encode())
            sums.append(f"{sha(target.read_bytes())}  {target.name}\n")
            print(target)
    (DIST / "SHA256SUMS").write_bytes("".join(sums).encode())


if __name__ == "__main__":
    build()
