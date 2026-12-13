"""Run shipped binaries and the real download script against local release fixtures."""

import hashlib
import json
import os
import subprocess
import tempfile
from pathlib import Path
from zipfile import ZipFile

WIN = os.name == "nt"
PROJECT = "moonstice" if WIN else "solstice"
ROOT = Path.cwd()
REVISION = subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip()


def run(cmd, env, *, ok=True, stdin=""):
    result = subprocess.run(
        cmd,
        check=False,
        env=env,
        input=stdin,
        text=True,
        encoding="utf-8",
        errors="replace",
        capture_output=True,
        timeout=60,
    )
    if (result.returncode == 0) != ok:
        raise RuntimeError(f"{cmd}: {result.stdout} {result.stderr}")
    return result.stdout + result.stderr


def bootstrap(work, env, archive):
    digest = hashlib.sha256(archive.read_bytes()).hexdigest()
    env = dict(env, ARCHIVE=str(archive), FIXTURE=str(work / "release.json"))
    if WIN:
        script = work / "fixture.ps1"
        script.write_text("""
$ErrorActionPreference = 'Stop'
function Invoke-RestMethod { Get-Content -Raw -LiteralPath $env:FIXTURE | ConvertFrom-Json }
function Invoke-WebRequest {
    param([switch]$UseBasicParsing,$Uri,$OutFile)
    if ($Uri -notlike '*/download/v0.1.0/moonstice-apps.zip') { throw $Uri }
    Copy-Item -LiteralPath $env:ARCHIVE -Destination $OutFile
}
& ([scriptblock]::Create((Get-Content -Raw installer/Get-Moonstice.ps1))) apps --version
""")
        commands = [
            [shell, "-NoProfile", "-File", str(script)]
            for shell in ("powershell.exe", "pwsh.exe")
        ]
    else:
        curl = work / "curl"
        curl.write_text("""#!/bin/sh
set -eu
while [ "$1" != "-o" ]; do url=$1; shift; done
case "$url" in
  */releases/latest) cp "$FIXTURE" "$2" ;;
  */download/v0.1.0/solstice-apps.zip) cp "$ARCHIVE" "$2" ;;
  *) exit 2 ;;
esac
""")
        curl.chmod(0o700)
        env["PATH"] = str(work) + os.pathsep + env["PATH"]
        commands = [["sh", "installer/get.sh", "apps", "--version"]]
    for cmd in commands:
        for valid in (True, False):
            asset = {
                "name": archive.name,
                "digest": "sha256:" + (digest if valid else "0" * 64),
            }
            Path(env["FIXTURE"]).write_text(
                json.dumps({"tag_name": "v0.1.0", "assets": [asset]})
            )
            out = run(cmd, env, ok=valid)
            if (REVISION if valid else "checksum mismatch") not in out:
                raise RuntimeError(out)


def test(work):
    home = work / "Temporary Home"
    home.mkdir()
    env = dict(
        os.environ,
        HOME=str(home),
        USERPROFILE=str(home),
        APPDATA=str(home / "Roaming"),
        LOCALAPPDATA=str(home / "Local"),
        XDG_CONFIG_HOME=str(home / ".config"),
        TEMP=str(work),
        TMP=str(work),
        TMPDIR=str(work),
    )
    for part in ("apps", "desktop"):
        archive = ROOT / "dist" / f"{PROJECT}-{part}.zip"
        target = work / part
        with ZipFile(archive) as z:
            z.extractall(target)
        cmd = (
            ["pwsh", "-NoProfile", "-File", str(target / "Setup.ps1")]
            if WIN
            else ["sh", str(target / "setup.sh")]
        )
        if REVISION not in run(cmd + ["--version"], env):
            raise ValueError("Binary revision mismatch")
        if WIN and REVISION not in run([str(target / "Setup.cmd"), "--version"], env):
            raise ValueError("Windows launcher mismatch")
        listing = run(cmd + ["list"], env)
        if part == "apps":
            bootstrap(work, env, archive)
            components = [
                "zed",
                "vesktop",
                "nvim",
                "vscode",
                "telegram",
                "thunderbird",
                "obsidian",
                "zen",
            ]
            destination = home / (
                "Roaming/Zed/themes/moonstice.json"
                if WIN
                else ".config/zed/themes/solstice.json"
            )
        elif WIN:
            components = ["yasb", "starship", "terminal", "hotkeys"]
            destination = home / ".config/yasb/config.yaml"
        else:
            if "desktop" not in listing:
                raise ValueError(listing)
            result = run(cmd + ["install", "desktop", "--dry-run"], env, ok=False)
            if "initialize illogical-impulse" not in result:
                raise ValueError(result)
            continue
        if any(c not in listing for c in components):
            raise ValueError(listing)
        run(cmd + ["install", *components, "--dry-run"], env)
        run(cmd, env, stdin="install\n" + " ".join(components) + "\nn\n", ok=False)
        if destination.exists():
            raise ValueError("Preview or cancellation wrote a file")
        run(cmd + ["install", *components, "--yes"], env)
        if part == "apps":
            theme = "Moonstice.theme.css" if WIN else "Solstice.theme.css"
            config = home / ("Roaming" if WIN else ".config")
            installed = config / "vesktop/themes" / theme
            if installed.read_bytes() != (target / "apps/vesktop" / theme).read_bytes():
                raise ValueError("Vesktop theme mismatch")
        original = destination.read_bytes()
        run(cmd + ["update", *components, "--yes"], env)
        destination.write_bytes(b"personal edit")
        run(cmd + ["uninstall", *components, "--yes"], env, ok=False)
        if destination.read_bytes() != b"personal edit":
            raise ValueError("Lost user edits")
        destination.write_bytes(original)
        run(cmd + ["uninstall", *components, "--yes"], env)
        if destination.exists():
            raise ValueError("Uninstall failed")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as tmp:
        test(Path(tmp))
    print("Release launchers, digest failure, preview, conflict and uninstall passed")
