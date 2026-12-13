# Moonstice security and releases

[Русский](security-and-releases.ru.md) · [Maintenance](README.md)

## 1. Verify a download

Download the ZIP and SHA256SUMS from the same [release](https://github.com/shadedfern/moonstice-windots/releases). Open the download directory and compare each downloaded archive with its named entry. Stop if any entry is missing or differs.

```powershell
Get-FileHash .\moonstice-apps.zip -Algorithm SHA256
Get-FileHash .\moonstice-desktop.zip -Algorithm SHA256
Get-Content .\SHA256SUMS
```

The downloader compares SHA-256 with GitHub metadata. Verify build provenance separately with the GitHub CLI. Substitute the desktop filename when applicable.

```powershell
gh attestation verify moonstice-apps.zip --repo shadedfern/moonstice-windots --signer-workflow shadedfern/moonstice-windots/.github/workflows/setup.yml --source-ref refs/heads/main
```

This binds the file to the build workflow and main branch. It does not sign the bootstrap script or replace source review. If you do not trust the branch, download and verify the archive manually before running it.

## 2. Local data

Setup runs as the current user. Keep state, recovery journals and profiles private. For troubleshooting share the build revision, action, component and error message with personal paths removed.

## 3. Release procedure

After successful checks on main the [release script](../.github/scripts/release.py) prepares a GitHub Releases draft. The first tag is `v0.1.0`. Subsequent versions use first-parent commit subjects since the last version tag. A breaking `!` increments the major version, `feat` increments the minor version and other changes increment the patch.

The job checks that main still points to the tested revision. It never replaces a pending draft or publishes it automatically. If main has advanced, review and resolve the previous draft before dispatching the workflow again on main. Avoid publishing stale assets.

1. Run [verification](README.md#3-verification) on a clean commit. Compare `git rev-parse HEAD` with REVISION in both archives.
2. Verify dist checksums and the inner SHA256SUMS in each ZIP. Check x64 and ARM64 binaries and component lists. Windows screenshots and Moonlight.jpg stay out of the ZIPs pending provenance review.
3. Test installation and removal in a disposable environment. Check the draft for `moonstice-apps.zip`, `moonstice-desktop.zip` and `SHA256SUMS`. Verify attestations before publication.
4. After approval, publish, download the archives again, verify hashes and run `list`. The downloader selects the latest public release and requires a SHA-256 digest for the requested asset.

## 4. Incident response

On a mismatch, pause distribution, record the tag and revision, review source and publishing access, and notify users if a suspect asset was available. Publish a corrected build under a new tag. Existing downloads cannot be revoked automatically. For interrupted installs, follow [recovery](../installer/README.md#status-and-recovery).
