"""Check the Moonstice theme packages offline. Requires Python 3.10+."""

import argparse
import json
import re
from pathlib import Path
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

ROOT = Path(__file__).resolve().parent


def read(path):
    return json.loads((ROOT / path).read_text(encoding="utf-8"))


def package(file, sources, build=False, metadata=()):
    path = ROOT / file
    files = {name: (ROOT / source).read_bytes() for name, source in sources.items()}
    if build:
        with ZipFile(path, "w") as archive:
            for name, data in files.items():
                archive.writestr(ZipInfo(name), data, compress_type=ZIP_DEFLATED)
    with ZipFile(path) as archive:
        if (
            sorted(archive.namelist()) != sorted([*files, *metadata])
            or archive.testzip()
        ):
            raise ValueError(f"Unexpected or damaged entries in {file}")
        for name, data in files.items():
            if archive.read(name) != data:
                raise ValueError(f"Rebuild {file}, {name} has changed")


def check_editors():
    scheme = next(
        s
        for s in read("../terminal/appearance.json")["schemes"]
        if s["name"] == "Lunar Graphite"
    )
    zed = read("zed/moonstice.json")["themes"][0]
    extension = read("vscode/package.json")["contributes"]["themes"][0]
    code = read("vscode/" + extension["path"])
    lua = (ROOT / "nvim/colors/moonstice.lua").read_text(encoding="utf-8")
    ansi = re.findall(r"#[\dA-F]{6}", lua.split("local ansi = {")[1].split("}")[0])
    if not zed["name"] == extension["label"] == code["name"] == scheme["name"]:
        raise ValueError("Inconsistent theme names")
    keys = ["black", "red", "green", "yellow", "blue", "purple", "cyan", "white"]
    keys += ["bright" + key.title() for key in keys]
    if ansi != [scheme[key] for key in keys]:
        raise ValueError("Neovim ANSI palette differs from Windows Terminal")
    for key in keys:
        color = key.lower().replace("purple", "magenta").replace("bright", "bright_")
        vscode = "terminal.ansi" + color.title().replace("_", "")
        if (
            not scheme[key]
            == zed["style"]["terminal.ansi." + color]
            == code["colors"][vscode]
        ):
            raise ValueError(f"ANSI mismatch for {key}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--build", action="store_true", help="rebuild Telegram and Thunderbird packages"
    )
    args = parser.parse_args()
    check_editors()
    for path in (
        "vesktop/Moonstice.theme.css",
        "zen/Moonstice.css",
        "obsidian/Moonstice.css",
    ):
        css = (ROOT / path).read_text(encoding="utf-8")
        if "#1A1C22" not in css or "#B9C1D8" not in css or "@import" in css:
            raise ValueError(f"Check the palette and dependencies in {path}")
    theme = read("thunderbird/manifest.json")
    if (
        set(theme)
        != {
            "manifest_version",
            "name",
            "description",
            "author",
            "version",
            "browser_specific_settings",
            "theme",
        }
        or theme["theme"]["properties"]["color_scheme"] != "dark"
    ):
        raise ValueError("Expected a static dark theme")
    palette = (
        (ROOT / "telegram/colors.tdesktop-theme")
        .read_text(encoding="utf-8")
        .splitlines()
    )
    if (
        len({line.split(":")[0] for line in palette}) != 467
        or not all(
            re.fullmatch(r"\w+: #[\da-fA-F]{6}(?:[\da-fA-F]{2})?;", line)
            for line in palette
        )
        or len(palette) != 467
    ):
        raise ValueError("Check Telegram 7.5.2 theme keys and colors")
    package(
        "thunderbird/Moonstice.xpi",
        {"manifest.json": "thunderbird/manifest.json"},
        args.build,
    )
    package(
        "telegram/Moonstice.tdesktop-theme",
        {
            name: "telegram/" + name
            for name in ("colors.tdesktop-theme", "background.png")
        },
        args.build,
    )
    package(
        "Moonstice.vsix",
        {
            "extension/package.json": "vscode/package.json",
            "extension/moonstice-color-theme.json": "vscode/moonstice-color-theme.json",
            "extension/LICENSE.txt": "vscode/LICENSE",
            "extension/readme.md": "vscode/README.md",
        },
        metadata=("extension.vsixmanifest", "[Content_Types].xml"),
    )
    print("Editor palettes, CSS markers, manifests and package contents passed.")


if __name__ == "__main__":
    main()
