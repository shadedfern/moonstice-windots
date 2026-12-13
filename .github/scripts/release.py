"""Plan a release from public history. Only the draft command contacts GitHub."""

import hashlib
import json
import os
import re
import subprocess
import sys
import zipfile
from pathlib import Path

DIST = Path("dist")
TAG = re.compile(r"v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)")
SUBJECT = re.compile(
    r"(feat|fix|perf|build|chore|ci|docs|refactor|revert|style|test)(?:\([\w./-]+\))?(!)?: \S.*"
)


def output(*args):
    return subprocess.check_output(args, text=True).strip()


def next_version(previous, messages):
    if not previous:
        return "v0.1.0"
    major, minor, patch = map(int, TAG.fullmatch(previous).groups())
    parsed = [SUBJECT.fullmatch(message) for message in messages]
    if any(m and m[2] for m in parsed):
        return f"v{major + 1}.0.0"
    if any(m and m[1] == "feat" for m in parsed):
        return f"v{major}.{minor + 1}.0"
    return f"v{major}.{minor}.{patch + 1}"


def version():
    tags = output(
        "git", "tag", "--merged", "HEAD", "--sort=-version:refname"
    ).splitlines()
    previous = next((t for t in tags if TAG.fullmatch(t)), None)
    if previous and output("git", "rev-list", "-1", previous) == output(
        "git", "rev-parse", "HEAD"
    ):
        return None
    messages = output(
        "git",
        "log",
        "--first-parent",
        "--format=%s",
        f"{previous}..HEAD" if previous else "HEAD",
    )
    return next_version(previous, messages.splitlines())


def digest(data):
    return hashlib.sha256(data).hexdigest()


def verify():
    revision = output("git", "rev-parse", "HEAD")
    if os.getenv("GITHUB_SHA", revision) != revision:
        raise ValueError("Wrong checkout")
    if Path("appearance.conf").exists():
        expected = ["limine-think.zip"]
    else:
        prefix = "moonstice" if Path("Setup.ps1").exists() else "solstice"
        expected = [f"{prefix}-{part}.zip" for part in ("apps", "desktop")]
    sums = []
    for name in expected:
        path = DIST / name
        sums.append(f"{digest(path.read_bytes())}  {name}\n")
        with zipfile.ZipFile(path) as z:
            names = z.namelist()
            if (
                len(names) != len(set(names))
                or z.testzip()
                or any(
                    n.startswith(("/", "apps/vesktop/profile/"))
                    or "\\" in n
                    or ".." in n.split("/")
                    for n in names
                )
            ):
                raise ValueError(f"Invalid archive {name}")
            if z.read("REVISION").decode().strip() != revision:
                raise ValueError("Mismatched revision")
            hashes = "".join(
                f"{digest(z.read(n))}  {n}\n"
                for n in sorted(names)
                if n != "SHA256SUMS"
            )
            if z.read("SHA256SUMS").decode() != hashes:
                raise ValueError("Inner checksum mismatch")
            if name == "limine-think.zip":
                for n in (
                    "appearance.conf",
                    "think.png",
                    "preview.png",
                    "README.md",
                    "README.ru.md",
                ):
                    if z.read(n) != Path(n).read_bytes():
                        raise ValueError(n)
            else:
                suffix = ".exe" if name.startswith("moonstice") else ""
                for arch in ("amd64", "arm64"):
                    if not z.read(f"bin/setup-{arch}{suffix}").startswith(
                        b"MZ" if suffix else b"\x7fELF"
                    ):
                        raise ValueError("Unexpected binary format")
                if any(n.startswith("apps/") for n in names) != name.endswith(
                    "-apps.zip"
                ):
                    raise ValueError("Wrong bundle contents")
    if (DIST / "SHA256SUMS").read_text() != "".join(sums):
        raise ValueError("Outer checksum mismatch")
    print("Verified", revision, *expected)
    return [str(DIST / n) for n in [*expected, "SHA256SUMS"]]


def draft():
    files = verify()
    sha = output("git", "rev-parse", "HEAD")
    if os.environ.get("GITHUB_REF") != "refs/heads/main" or sha != os.environ.get(
        "GITHUB_SHA"
    ):
        raise ValueError("Drafts require the tested main commit")
    tag = version()
    if not tag:
        print("Already tagged")
        return
    repo = os.environ["GITHUB_REPOSITORY"]
    if output("gh", "api", f"repos/{repo}/commits/main", "--jq", ".sha") != sha:
        raise ValueError("main has advanced. Use the newer run.")
    releases = json.loads(
        output(
            "gh", "api", "--paginate", "--slurp", f"repos/{repo}/releases?per_page=100"
        )
    )
    for page in releases:
        for release in page:
            if (
                release["tag_name"] == tag
                or release["draft"]
                and TAG.fullmatch(release["tag_name"])
            ):
                print(
                    "Review the existing release before preparing another:",
                    release["html_url"],
                )
                return
    if output("git", "tag", "--list", tag):
        raise ValueError(f"Tag {tag} already exists")
    subprocess.run(
        [
            "gh",
            "release",
            "create",
            tag,
            "--repo",
            repo,
            "--target",
            sha,
            "--draft",
            "--title",
            tag,
            "--generate-notes",
            *files,
        ],
        check=True,
    )


def check():
    if (
        next_version(None, []) != "v0.1.0"
        or next_version("v0.1.9", ["fix: change"]) != "v0.1.10"
        or next_version("v1.1.1", ["feat(ui): change"]) != "v1.2.0"
        or next_version("v1.2.3", ["feat: item", "fix(core)!: change"]) != "v2.0.0"
    ):
        raise ValueError("Version test failed")
    title = os.getenv("PR_TITLE")
    if title and not SUBJECT.fullmatch(title):
        raise ValueError("Use a Conventional Commits title")
    print("Candidate:", version())


if __name__ == "__main__":
    {"check": check, "verify": verify, "draft": draft}[sys.argv[1]]()
