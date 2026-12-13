# Setup

[Desktop guide](../README.md) · [Русский](../README.ru.md) · [Applications](../apps/README.md)

Extract the complete release ZIP for your platform. The desktop and apps archives contain separate catalogs. Run the launcher from the extracted directory. Linux uses `sh setup.sh`. On Windows, double-click `Setup.cmd` or run `.\Setup.ps1`. Each bundle includes x64 and ARM64 executables. Use your regular account. Close the affected applications first.

## Workflow

With no arguments, choose an action and enter component names separated by spaces. Review every destination before confirming. Press Enter at the confirmation prompt to cancel. A release binary looks for assets beside its parent directory. Keep the bundle together.

| Arguments after the launcher | Result |
| --- | --- |
| `list` | Available components and destinations |
| `status` | Installed, modified and unmanaged targets for this catalog |
| `install zed vesktop --dry-run` | Preview without writing configuration or backups |
| `install zed vesktop` | Confirm a plan and install the two themes |
| `update zed` | Apply an updated bundle to owned files only |
| `uninstall zed` | Restore the pre-install file or remove the file created by setup |
| `recover` | Roll back an interrupted file transaction |
| `--version` | Build revision |

Use `--yes` for unattended confirmation after reviewing the plan. **Only** `install --replace` may adopt a different unmanaged file. It saves the original locally. Identical unmanaged files stay unowned. Changed managed files block the transaction, even with `--replace`. Save your edits elsewhere and restore the previously installed version before retrying. Keep the same home and configuration roots across runs. Only regular files inside the user home are supported. Linked paths require manual setup.

The application wizard copies standalone files. For packages and profile-specific settings, look in `~/Solstice/Imports` or `%USERPROFILE%\Moonstice\Imports` and follow the printed instructions. Uninstall removes managed copies. Revert any imports, enabled themes or manual edits inside the app separately.

## Desktop boundaries

- **Linux** — run `sh setup.sh install desktop --dry-run` and then repeat without the preview flag. The desktop is a separate transaction using the existing Python manager, pinned end4-pC checkout and ii configuration. Use `update desktop` or `uninstall desktop` with that same launcher. Original shell entry points still work. Desktop state stays in `~/.local/state/solstice`.
- **Windows** — choose `yasb`, `terminal`, `starship` or `hotkeys`. Terminal stages an appearance fragment. The wizard installs the Starship preset at its default path and copies whkd files without starting a listener. Windhawk, Windows preferences, font installation, imports and PowerShell initialization remain manual. Use one installation method per component.

## Recovery

The Go installer keeps its ledger and original contents under `~/.local/state/solstice-setup` or `%LOCALAPPDATA%\Moonstice\Setup`. Keep that directory private. Before replacing files it records the transaction in `pending.json`. A write failure triggers rollback. After a crash, confirm every installer process has stopped before removing an empty stale `lock` directory. Run `recover` if a journal remains. Recovery refuses to overwrite subsequent edits. Preserve the journal and edited files before any manual repair. A transaction is limited to 32 MiB of serialized state. Empty directories can remain after removal.

## Distribution and development

Download the appropriate ZIP and verify it against the release's SHA256SUMS. The optional download scripts select the latest public GitHub release, require an asset SHA-256 digest and check it before extraction. This trusts the GitHub repository and release metadata. There is no independent signing key. The scripts print the temporary folder and leave it available for inspection. Remove it when finished. Use a fresh release for updates.

For a source checkout, install Go 1.25 or later. Run `go test ./...` and `go vet ./...` inside `installer`. Build a local binary in the repository's `bin` folder, or use the shell or PowerShell launcher. Delete stale development binaries before rebuilding. To package a clean commit, run `python3 installer/build.py` from the root with Git and Go on PATH. The build reads Git objects, excludes live profiles and produces both ZIPs and SHA256SUMS in `dist/`. The Windows reference wallpaper and screenshots are excluded pending provenance review.

The two checkouts carry matching Go sources and build scripts for independent offline builds. Make shared changes in Solstice first, mirror the files into Moonstice and run both suites before release.
